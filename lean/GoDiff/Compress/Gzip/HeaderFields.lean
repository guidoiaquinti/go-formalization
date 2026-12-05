import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Gzip.HeaderFields

open GoLean.Compress.Gzip

private def render (result : FieldResult) (payload : List Nat) : String :=
  let bytes := String.intercalate "," (result.buffer.map toString)
  let calls := result.calls.map fun (stringWrite,data) =>
    let head := String.intercalate "," ((data.take 2).map toString)
    s!"{stringWrite}:{data.length}:{head}:{data == payload}"
  String.intercalate " " (s!"{result.error} {bytes}" :: calls)

def main : IO Unit := runTuple fun row => do
  let failAt :: length :: filler :: text := row
    | throw (IO.userError "expected error index, extra length, filler byte and runes")
  let data := List.replicate length.toNat filler.toNat
  let text := text.map Int.toNat
  let write := fun index (_ : Bool) (_ : List Nat) => Int.ofNat index == failAt
  let buffer := [1,2,3,4,5,6,7,8,9,10]
  return s!"{render (writeBytes write buffer data) data} / {render (writeString write buffer text) text}"
