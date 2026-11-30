import GoLean.Time.Location

namespace GoLean.Time

private def binaryWord (width : Nat) (n : Int) : List Nat :=
  let word := (BitVec.ofInt (8*width) n).toNat
  (List.range width).reverse.map fun i => word / 256^i % 256

def timeBinaryHeader (t : ClockWords) (utc : Bool) (offset : Int) :
    Except String (List Nat × List Nat) :=
  let mins := if utc then -1 else offset.tdiv 60
  let secs := if utc then 0 else offset.tmod 60
  if !utc && (mins < -32768 || mins == -1 || mins > 32767) then
    .error "Time.MarshalBinary: unexpected zone offset"
  else
    let version := if secs == 0 then 1 else 2
    let first := version :: binaryWord 8 (clockSec t) ++ binaryWord 4 (Int.ofNat (clockNsec t)) ++ binaryWord 2 mins
    .ok (first, if version == 1 then [] else binaryWord 1 secs)

structure BinaryBuffer where
  visible : List Nat
  old : List Nat
  shared : Bool

private def appendBinaryChunk (b : BinaryBuffer) (bytes : List Nat) : BinaryBuffer :=
  let size := b.visible.length + bytes.length
  let shared := b.shared && size ≤ b.old.length
  ⟨b.visible ++ bytes, if shared then b.visible ++ bytes ++ b.old.drop size else b.old, shared⟩

def timeAppendBinary (t : ClockWords) (utc : Bool) (offset : Int)
    (b : BinaryBuffer) : BinaryBuffer × Option String :=
  match timeBinaryHeader t utc offset with
  | .error err => (b, some err)
  | .ok (first, last) => (appendBinaryChunk (appendBinaryChunk b first) last, none)

def timeMarshalBinary (t : ClockWords) (utc : Bool) (offset : Int) : Except String (List Nat) :=
  (timeBinaryHeader t utc offset).map fun (a,b) => a ++ b

def timeGobEncode := timeMarshalBinary

private def readWord (data : List Nat) : Nat := data.foldl (fun a b => a*256+b) 0

def timeUnmarshalBinary (data : List Nat) (localOffset : Int) : Except String (LocatedTime × Int) :=
  match data with
  | [] => .error "Time.UnmarshalBinary: no data"
  | ver :: rest =>
    if ver != 1 && ver != 2 then .error "Time.UnmarshalBinary: unsupported version"
    else if rest.length != (if ver == 1 then 14 else 15) then
      .error "Time.UnmarshalBinary: invalid length"
    else
      let sec := BitVec.ofNat 64 (readWord (rest.take 8))
      let nano := (BitVec.ofNat 32 (readWord ((rest.drop 8).take 4))).toInt
      let mins := (BitVec.ofNat 16 (readWord ((rest.drop 12).take 2))).toInt
      let secs := if ver == 1 then 0 else (BitVec.ofNat 8 (rest[14]?.getD 0)).toInt
      let offset := mins*60 + secs
      let loc := if offset == -60 then 1 else if offset == localOffset then 2 else 3
      .ok (clockSetLoc ⟨⟨BitVec.ofInt 64 nano, sec⟩, 0⟩ loc, if loc == 1 then 0 else offset)

def timeGobDecode := timeUnmarshalBinary

theorem timeAppendBinary_badOffset (t : ClockWords) (b : BinaryBuffer) :
    (timeAppendBinary t false (-60) b).1.visible = b.visible := rfl

theorem timeMarshalBinary_zero :
    timeMarshalBinary ⟨0,0⟩ true 0 = .ok ([1] ++ List.replicate 12 0 ++ [255,255]) := rfl

theorem timeGobEncode_zero :
    timeGobEncode ⟨0,0⟩ true 0 = .ok ([1] ++ List.replicate 12 0 ++ [255,255]) := rfl

theorem timeUnmarshalBinary_empty (o : Int) :
    timeUnmarshalBinary [] o = .error "Time.UnmarshalBinary: no data" := rfl

theorem timeGobDecode_unknown (o : Int) :
    timeGobDecode [3] o = .error "Time.UnmarshalBinary: unsupported version" := rfl

end GoLean.Time
