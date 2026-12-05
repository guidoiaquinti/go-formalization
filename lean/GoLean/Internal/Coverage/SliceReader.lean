import GoLean.Internal.Coverage.SliceWriter

namespace GoLean.Internal.Coverage.SliceReader

structure Reader where
  bytes : List Nat
  readonly : Bool
  position : BitVec 64

def newReader (bytes : List Nat) (readonly : Bool) : Reader :=
  ⟨bytes,readonly,0⟩

def offset (state : Reader) : BitVec 64 := state.position

def seek (state : Reader) (shift : BitVec 64) (whence : Int) :
    Reader × Int × Nat × Int :=
  let (next,position,code,invalid) :=
    SliceWriter.seek ⟨state.bytes,state.position⟩ shift whence
  ({state with position := next.offset},position,code,invalid)

def read (state : Reader) (destination : List Nat) : Reader × List Nat × Nat :=
  let (next,result,count) := SliceWriter.read ⟨state.bytes,state.position⟩ destination
  ({state with position := next.offset},result,count)

private def take (state : Reader) (length : Nat) : Reader × Option (List Nat) :=
  if state.position.toNat + length > state.bytes.length then (state,none)
  else
    ({state with position := state.position + BitVec.ofNat 64 length},
      some ((state.bytes.drop state.position.toNat).take length))

private def word (bytes : List Nat) : Nat :=
  bytes.foldr (fun byte value => byte+256*value) 0

def readUint8 (state : Reader) : Reader × Option Nat :=
  let (next,bytes) := take state 1
  (next,bytes.map word)

def readUint32 (state : Reader) : Reader × Option Nat :=
  let (next,bytes) := take state 4
  (next,bytes.map word)

def readUint64 (state : Reader) : Reader × Option Nat :=
  let (next,bytes) := take state 8
  (next,bytes.map word)

private def uleb (state : Reader) (value : BitVec 64) (shift : Nat) :
    List Nat → Reader × Option Nat
  | [] => (state,none)
  | byte :: rest =>
    let next := {state with position := state.position+1}
    let word := value ||| (BitVec.ofNat 64 (byte%128) <<< shift)
    if byte < 128 then (next,some word.toNat) else uleb next word (shift+7) rest

def readULEB128 (state : Reader) : Reader × Option Nat :=
  uleb state 0 0 (state.bytes.drop state.position.toNat)

def toStringBytes (bytes : List Nat) : List Nat := bytes

def readString (state : Reader) (length : Int) : Reader × Option (List Nat × Bool) :=
  if length < 0 then (state,none)
  else
    let (next,bytes) := take state length.toNat
    (next,bytes.map fun data => (toStringBytes data,state.readonly && !data.isEmpty))

theorem newReader_fields (bytes : List Nat) (readonly : Bool) :
    newReader bytes readonly = ⟨bytes,readonly,0⟩ := rfl
theorem offset_value (state : Reader) : offset state = state.position := rfl
theorem seek_unsupported (state : Reader) (shift : BitVec 64) (whence : Int)
    (invalid : whence < 0 ∨ whence > 2) : seek state shift whence = (state,0,2,whence) := by
  cases state
  simp [seek, SliceWriter.seek, invalid]
theorem read_empty (state : Reader) : (read state []).2 = ([],0) := by
  simp [read, SliceWriter.read]
theorem readUint8_empty : (readUint8 (newReader [] false)).2 = none := rfl
theorem readUint32_empty : (readUint32 (newReader [] false)).2 = none := rfl
theorem readUint64_empty : (readUint64 (newReader [] false)).2 = none := rfl
theorem readULEB128_empty : (readULEB128 (newReader [] false)).2 = none := rfl
theorem toStringBytes_value (bytes : List Nat) : toStringBytes bytes = bytes := rfl
theorem readString_negative (state : Reader) (length : Int) (negative : length < 0) :
    readString state length = (state,none) := by simp [readString, negative]

end GoLean.Internal.Coverage.SliceReader
