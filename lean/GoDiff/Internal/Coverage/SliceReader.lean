import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.SliceReader

open GoLean.Internal.Coverage.SliceReader

private def render (bytes : List Nat) := String.intercalate "," (bytes.map toString)
private def number (result : Reader × Option Nat) : String :=
  s!"{result.1.position.toInt}:{result.2.elim "panic" toString}"

def main : IO Unit := runTuple fun row => do
  let ro :: start :: shift :: whence :: capacity :: length :: bytes := row
    | throw (IO.userError "expected offsets, lengths and bytes")
  let bytes := bytes.map Int.toNat
  let created := newReader bytes (ro != 0)
  let state := {created with position := BitVec.ofInt 64 start}
  let (sought,position,code,invalid) := seek state (BitVec.ofInt 64 shift) whence
  let (rd,destination,count) := read sought (List.replicate capacity.toNat 165)
  let (str,value) := readString sought length
  let value := value.elim "panic" fun (text,alias) => s!"{alias}:{render text}"
  return s!"{offset created |>.toInt} {created.readonly} / {position} {code} {invalid} {(offset sought).toInt} / {count} {rd.position.toInt}:{render destination} / {number (readUint8 sought)} {number (readUint32 sought)} {number (readUint64 sought)} {number (readULEB128 sought)} / {str.position.toInt}:{value} / {render (toStringBytes bytes)}"
