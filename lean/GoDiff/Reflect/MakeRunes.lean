import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.MakeRunes

open GoLean.Reflect

def main : IO Unit := runTuple fun row => do
  let target :: readOnly :: nilSlice :: backingId :: offset :: len :: cap :: runes := row
    | throw (IO.userError "expected target, permissions, slice header and backing runes")
  let backing := backingId.toNat
  let source : Option ByteSliceHeader :=
    if nilSlice == 1 then none else some ⟨backing, offset.toNat, len.toNat, cap.toNat⟩
  let result := makeRunes (readOnly == 1) source target.toNat
  let storage (id i : Nat) := if id == backing then runes[i]?.getD 0 else 0
  let updated (id i : Nat) :=
    let rune := storage id i
    if id == backing && i == offset.toNat then (if rune = 0 then -1 else 0) else rune
  let render (values : Nat → Nat → Int) (size : Nat) :=
    String.join ((List.range size).map fun pos =>
      " " ++ toString ((runeSliceRead result.header values pos).getD 0))
  let size := (result.header.map ByteSliceHeader.length).getD 0
  let capacity := (result.header.map ByteSliceHeader.capacity).getD 0
  return s!"{result.target} {result.flags} {if result.header.isNone then 1 else 0} {size} {capacity}" ++
    render storage size ++ ";" ++ render updated size
