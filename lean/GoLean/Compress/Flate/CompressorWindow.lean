import GoLean.Compress.Flate.CompressorStream
import GoLean.Compress.Flate.FastHistory
import GoLean.Compress.Flate.HashWindow
import Std.Data.HashMap

namespace GoLean.Compress.Flate.CompressorWindow

open BlockWriter (Bytes)
open CompressorStream (Compressor)
open FastHistory (History)

structure Level where
  number : Int := 0
  good : Nat := 0
  lazy : Nat := 0
  nice : Nat := 0
  chain : Nat := 0

structure Advanced where
  index : Nat := 0
  hashOffset : Int := 0
  length : Nat := 0
  offset : Nat := 0
  chainHead : Int := 0
  maxInsertIndex : Nat := 0
  literalCounter : Nat := 0
  head : Std.HashMap Nat Int := {}
  previous : Std.HashMap Nat Int := {}
  matchScratch : Array Nat := Array.replicate 262 0

structure State where
  stream : Compressor
  params : Level := {}
  fill : Nat := 0
  step : Nat := 0
  fast : Option History := none
  advanced : Option Advanced := none
  blockStart : Nat := 0
  byteAvailable : Bool := false
  tokens : TokenState

def emptyTokens : TokenState := indexTokens []

def zero : State := ⟨{ writer := BlockWriter.fresh 0 0,window := #[] },{},0,0,none,none,0,false,emptyTokens⟩

/-- Go 1.27.0 compress/flate/deflate.go:355. Replaces the window
and initializes the active matching state when one is installed. -/
def initDeflate (d : State) : State :=
  let stream := { d.stream with window := Array.replicate 65536 0,error := 0 }
  let advanced := d.advanced.map fun s => { s with index := 0,hashOffset := 1,length := 3,offset := 0,chainHead := -1 }
  { d with stream,advanced,byteAvailable := false }

private def nextLevel : Int → Level
  | 7 => ⟨7,8,12,16,24⟩
  | 8 => ⟨8,16,30,40,64⟩
  | _ => ⟨9,32,258,258,1024⟩

structure Initialized where
  state : State
  error : Option String := none

/-- Go 1.27.0 compress/flate/deflate.go:717. The numeric callback tags
identify the actual fill and compression step installed for each level. -/
def init (d : State) (sink : Nat) (level : Int) : Initialized :=
  let install := fun (d : State) (penalty capacity fill step : Nat) =>
    let stream := { d.stream with
      writer := BlockWriter.fresh sink penalty
      window := Array.replicate capacity 0
      huffmanOnly := level == -2 }
    { d with fill,step,stream }
  if level == 0 then
    ⟨install { d with params := { d.params with number := 0 } } 0 65535 1 1,none⟩
  else if level == -2 then
    ⟨install { d with params := { d.params with number := -2 } } 10 32768 1 2,none⟩
  else if level == -1 || 1 ≤ level && level ≤ 6 then
    let level := if level == -1 then 6 else level
    let history := (FastHistory.newFastEnc level).map Prod.snd
    ⟨install { d with params := { d.params with number := level },fast := history } 7 65535 1 3,none⟩
  else if 7 ≤ level && level ≤ 9 then
    let d := install { d with params := nextLevel level,advanced := some {} } 8 65536 2 4
    ⟨initDeflate d,none⟩
  else
    ⟨{ d with stream := { d.stream with writer := BlockWriter.fresh sink 0 } },
      some s!"flate: invalid compression level {level}: want value in range [-2, 9]"⟩

/-- Go 1.27.0 compress/flate/deflate.go:818. -/
def newWriter (sink : Nat) (level : Int) : Except String State :=
  let actual := init zero sink level
  match actual.error with | some issue => .error issue | none => .ok actual.state

private def resetBitWriter (s : BlockWriter.State) (sink : Nat) : BlockWriter.State :=
  { s with
    core := { s.core with sink,bits := 0,nbits := 0,nbytes := 0,error := 0,previous := 0,writes := [] }
    wroteHuffman := false }

private def clearAdvanced (s : Advanced) : Advanced :=
  { s with
    index := 0
    hashOffset := 1
    length := 3
    offset := 0
    chainHead := -1
    head := {}
    previous := {}
    literalCounter := 0
    maxInsertIndex := 0 }

/-- Go 1.27.0 compress/flate/deflate.go:754. -/
def reset (d : State) (sink : Nat) : State :=
  let stream := { d.stream with
    writer := resetBitWriter d.stream.writer sink
    sync := false
    error := 0
    windowEnd := 0 }
  let d := { d with stream }
  if let some fast := d.fast then
    { d with fast := some (FastHistory.reset fast),tokens := tokensReset d.tokens }
  else if d.params.chain == 0 then d
  else { d with advanced := d.advanced.map clearAdvanced,blockStart := 0,
                byteAvailable := false,tokens := tokensReset d.tokens }

private def rebase (data : Std.HashMap Nat Int) (delta : Int) : Std.HashMap Nat Int :=
  data.fold (fun out slot value => out.insert slot (max (value-delta) 0)) {}

/-- Go 1.27.0 compress/flate/deflate.go:129. The input state has a
full-size lazy window, and hash entries and offsets fit signed 32-bit fields. -/
def fillDeflate (d : State) (input : Bytes) : Option (Nat × State) := do
  let s ← d.advanced
  let (d,s) :=
    if s.index < 65274 then (d,s)
    else
      let window := d.stream.window.extract 32768 65536 ++ d.stream.window.extract 32768 65536
      let stream := { d.stream with window,windowEnd := d.stream.windowEnd-32768 }
      let d := { d with stream,blockStart := if d.blockStart < 32768 then 2147483647 else d.blockStart-32768 }
      let s := { s with index := s.index-32768,hashOffset := s.hashOffset+32768 }
      let delta := s.hashOffset-1
      if s.hashOffset ≤ 268435456 then (d,s)
      else (d,{ s with hashOffset := 1,chainHead := s.chainHead-delta,
                       previous := rebase s.previous delta,head := rebase s.head delta })
  let (written,stream) := CompressorStream.fillBlock d.stream input
  return (written,{ d with advanced := some s,stream })

private def hashDictionary (s : Advanced) (window : Bytes) (n : Nat) : Advanced := Id.run do
  let mut s := s
  for j in [:(n+256-4)/256] do
    let start := j*256
    let stop := min (start+259) n
    let block := (window.extract start stop).toList.map (BitVec.ofNat 8)
    let count := min 256 (block.length-3)
    if count != 0 then
      let (_,hashes) := bulkHash4 block count (s.matchScratch.toList.map (BitVec.ofNat 32))
      let values := (hashes.take count).zipIdx
      s := { s with matchScratch := hashes.toArray.map BitVec.toNat }
      for (value,i) in values do
        let pos := start+i
        let h := value.toNat % 131072
        let previous := s.head.getD h 0
        s := { s with head := s.head.insert h (Int.ofNat pos+s.hashOffset),
                       previous := s.previous.insert (pos%32768) previous }
  return { s with index := n }

abbrev Encode := History → Bytes → TokenState → History × TokenState

/-- Go 1.27.0 compress/flate/deflate.go:203. Fast encoding is passed in
as the selected algorithm; the fill operation discards its tokens. -/
def fillWindow (encode : Encode) (d : State) (bytes : Bytes) : Option State := do
  if d.params.number ≤ 0 then return d
  if let some h := d.fast then
    let input := bytes.extract (bytes.size-32768) bytes.size
    let (history,tokens) := encode h input d.tokens
    return { d with fast := some history,tokens := tokensReset tokens }
  let s ← d.advanced
  let input := bytes.extract (bytes.size-32768) bytes.size
  let (n,stream) := CompressorStream.fillBlock d.stream input
  let s := hashDictionary s stream.window n
  return { d with stream,advanced := some s }

def shortEncode (h : History) (bytes : Bytes) (tokens : TokenState) : History × TokenState :=
  let h := if h.current ≥ FastHistory.resetThreshold && h.bytes.isEmpty then
    { h with current := FastHistory.maxOffset } else h
  let h := ((FastHistory.addBlock h (bytes.map (BitVec.ofNat 8))).map Prod.snd).getD h
  (h,{ tokens with n := UInt16.ofNat bytes.size })

structure PresetWriter where
  state : State
  dictionary : Option Bytes

/-- Go 1.27.0 compress/flate/deflate.go:835. For fast levels this
projection admits short dictionaries below the first match-search threshold. -/
def newWriterDict (sink : Nat) (level : Int) (dictionary : Option Bytes) : Except String PresetWriter := do
  let d ← newWriter sink level
  match fillWindow shortEncode d (dictionary.getD #[]) with
  | none => .error "missing advanced state"
  | some state => return ⟨state,dictionary⟩

/-- Go 1.27.0 compress/flate/deflate.go:878. -/
def writerReset (w : PresetWriter) (sink : Nat) : Option PresetWriter := do
  let state ← fillWindow shortEncode (reset w.state sink) (w.dictionary.getD #[])
  return { w with state }

theorem initDeflate_window (d : State) : (initDeflate d).stream.window.size = 65536 := by
  simp [initDeflate]

theorem init_default (sink : Nat) : (init zero sink (-1)).state.params.number = 6 := rfl

theorem newWriter_invalidLevel (sink : Nat) :
    (newWriter sink 10).isOk = false := rfl

theorem reset_clearsWindowEnd (d : State) (sink : Nat) :
    (reset d sink).stream.windowEnd = 0 := by
  cases hFast : d.fast with
  | none => by_cases hChain : d.params.chain = 0 <;> simp [reset,hFast,hChain]
  | some history => simp [reset,hFast]

theorem fillDeflate_noAdvanced (d : State) (input : Bytes) (missing : d.advanced = none) :
    fillDeflate d input = none := by simp [fillDeflate,missing]

theorem fillWindow_disabled (encode : Encode) (d : State) (data : Bytes)
    (disabled : d.params.number ≤ 0) : fillWindow encode d data = some d := by
  simp [fillWindow,disabled]

theorem newWriterDict_retainsBytes (sink : Nat) (data : Option Bytes) :
    (newWriterDict sink 0 data).toOption.map PresetWriter.dictionary = some data := rfl

theorem writerReset_retainsBytes (sink : Nat) (data : Option Bytes) :
    (writerReset ⟨zero,data⟩ sink).map PresetWriter.dictionary = some data := rfl

end GoLean.Compress.Flate.CompressorWindow
