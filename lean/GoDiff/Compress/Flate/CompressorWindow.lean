import GoLean.Compress.Flate.CompressorWindow
import GoDiff.Compress.Flate.BlockReport
import GoDiff.Math.Bits.Tuple

open GoLean.Compress.Flate
open CompressorWindow
open GoDiff.Compress.Flate.BlockReport

private def hashed (m : Std.HashMap Nat Int) : UInt64 :=
  m.fold (fun acc key value =>
    if value == 0 then acc
    else acc ^^^ (digestWords [key,(value % 2^32).toNat])) 0

private def advancedView (s : Advanced) : String :=
  s!"{s.index}:{s.hashOffset}:{s.length}:{s.offset}:{s.chainHead}:{s.maxInsertIndex}:{s.literalCounter}:" ++
  s!"{hashed s.head}:{hashed s.previous}:{digestWords s.matchScratch.toList}"

private def sample (window : Array Nat) (last : Nat) : List Nat :=
  let positions := List.range 96 ++ (List.range 8).map (· + (last-8)) ++
    (List.range 20).map (· + 32760) ++ (List.range 12).map (· + (window.size-12))
  positions.map (fun i => window[i]?.getD 0)

private def fastView (h : FastHistory.History) : String :=
  s!"{h.current}:{h.capacity}:{h.bytes.size}:{digestWords (h.bytes.toList.map BitVec.toNat)}"

private def display (d : State) : String :=
  let p := d.params
  let s := d.stream
  let tokens := d.tokens
  s!"{p.number}:{p.good}:{p.lazy}:{p.nice}:{p.chain}:{d.fill}:{d.step}:{d.blockStart}:{d.byteAvailable}|" ++
  s!"{s.window.size}:{s.windowEnd}:{s.sync}:{s.error}:{s.writer.penalty}:{digestWords (sample s.window s.windowEnd)}|" ++
  s!"{(d.fast.map fastView).getD "-"}|{(d.advanced.map advancedView).getD "-"}|" ++
  s!"{tokens.n.toNat}:{tokens.nFilled}:{(tokens.literalHist 91).toNat}:{(tokens.backing 0).toNat}|" ++ receipt s.writer

private def displayPreset (p : PresetWriter) : String :=
  let dict := p.dictionary.map fun data => s!"{data.size}:{digestWords data.toList}"
  display p.state ++ "|" ++ dict.getD "nil"

private def bytes (n seed : Nat) : Array Nat := (Array.range n).map (byteAt seed 3)

private def altered (d : State) (before pos : Nat) (hashOffset : Int) (style : Nat) : State :=
  let advanced := d.advanced.map fun a => { a with
    index := pos
    hashOffset
    length := 19
    offset := 7
    chainHead := -11
    maxInsertIndex := 73
    literalCounter := 501
    head := (a.head.insert 17 (hashOffset+103)).insert 18 (hashOffset-100000)
    previous := (a.previous.insert 5 (hashOffset+73)).insert 6 (hashOffset-5)
    matchScratch := a.matchScratch.set! 1 79 }
  let window := (List.range (min before d.stream.window.size)).foldl (fun w i =>
    w.set! i (byteAt 31 1 i)) d.stream.window
  let base := d.stream.writer.core
  let core := { base with
    bits := 19
    nbits := 5
    nbytes := 3
    previous := 17
    error := 2
    buffer := base.buffer.set! 1 88 }
  let writer := { d.stream.writer with core,wroteHuffman := true }
  let stream := { d.stream with writer,window,windowEnd := min before window.size,sync := true,error := 2 }
  let fast := d.fast.map fun h => { h with
    current := hashOffset
    capacity := if style%2 == 0 then 0 else 327675
    bytes := if style%2 == 0 then #[] else #[97,98] }
  let t := if style%2 == 0 then emptyTokens else tokensAddLiteral emptyTokens 91
  let t := { t with nFilled := 7 }
  { d with stream,advanced,fast,tokens := t,blockStart := style,byteAvailable := true }

def main : IO Unit := runTuple fun row => do
  let [op,level,n,before,pos,offset,seed,style,dict] := row | throw (IO.userError "expected compressor setup")
  let input := bytes n.toNat seed.toNat
  let dictionary := if dict == 0 then none else some input
  let base := (init zero 17 level).state
  let altered := fun d => altered d before.toNat pos.toNat offset style.toNat
  match op with
  | 0 =>
    let initialized := init zero 17 level
    return initialized.error.getD "ok" ++ "|" ++ display initialized.state
  | 1 =>
    match newWriter 17 level with
    | .ok d => return display d
    | .error err => return err
  | 2 =>
    let d := if style%2 == 0 then zero else { zero with advanced := some {} }
    return display (initDeflate (altered d))
  | 3 => return display (reset (altered base) 19)
  | 4 =>
    let r := fillDeflate (altered base) input
    return (r.map fun (nn,d) => s!"{nn}|{display d}").getD "panic"
  | 5 =>
    let d := altered base
    return ((fillWindow shortEncode d input).map display).getD "panic"
  | 6 =>
    match newWriterDict 17 level dictionary with
    | .ok d => return displayPreset d
    | .error err => return err
  | _ =>
    match newWriterDict 17 level dictionary with
    | .ok d => return ((writerReset { d with state := altered d.state } 19).map displayPreset).getD "panic"
    | .error err => return err
