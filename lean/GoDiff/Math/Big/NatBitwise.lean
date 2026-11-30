import GoLean.Math.Big.NatBitwise
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big
open GoLean.Math.Big.NatBitwise

private def wireWords (xs : List (BitVec width)) : String :=
  String.intercalate "," (xs.map (toString ·.toNat))

private def wire (z : NatStorage width) (r : NatStorageResult width) : String :=
  let old := if r.reused then r.slice.backing else z.backing
  s!"{r.slice.length}:{r.slice.nilSlice}:{r.reused}:{wireWords r.slice.backing}:{wireWords old}"

def main : IO Unit := runTuple fun row => do
  let width :: tag :: lenX :: lenY :: nilSlice :: lenZ :: capZ :: raw := row
    | throw (IO.userError "expected nat bitwise fixture")
  let width := width.toNat
  let words ← raw.mapM (wordInput width)
  let x := words.take lenX.toNat
  let y := if tag ≥ 3 then x else (words.drop lenX.toNat).take lenY.toNat
  let storage := (words.drop (lenX + lenY).toNat).take capZ.toNat
  let z : NatStorage width :=
    if tag == 1 || tag == 4 then ⟨x ++ [91,92],x.length,false⟩
    else if tag == 2 then ⟨y ++ [93,94],y.length,false⟩
    else ⟨storage,lenZ.toNat,nilSlice != 0⟩
  return String.intercalate "|" [
    wire z (bitAnd z x y), wire z (andNot z x y), wire z (bitOr z x y), wire z (bitXor z x y)]
