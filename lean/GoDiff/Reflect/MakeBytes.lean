import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeBytes

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: nilSlice :: backingID :: offset :: len :: cap :: bytes := row
    | throw (IO.userError "expected target, permissions, slice header and backing bytes")
  let backing := backingID.toNat
  let source : Option ByteSliceHeader :=
    if nilSlice == 1 then none else some ⟨backing, offset.toNat, len.toNat, cap.toNat⟩
  let result := makeBytes (readOnly == 1) source target.toNat
  let storage (id i : Nat) := if id == backing then (bytes[i]?.getD 0).toNat.toUInt8 else 0
  let modified (id i : Nat) :=
    let byte := storage id i
    if id == backing && i == offset.toNat then byte ^^^ 255 else byte
  let render (values : Nat → Nat → UInt8) (size : Nat) :=
    String.join ((List.range size).map fun pos =>
      let byte := (byteSliceRead result.header values pos).getD 0
      " " ++ toString byte.toNat)
  let size := (result.header.map ByteSliceHeader.length).getD 0
  let capacity := (result.header.map ByteSliceHeader.capacity).getD 0
  return s!"{result.target} {result.flags} {if result.header.isNone then 1 else 0} {size} {capacity}" ++
    render storage size ++ ";" ++ render modified size
