import GoLean.Math.Big.NatStorage
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big

private def wireWords (xs : List (BitVec width)) : String :=
  String.intercalate "," (xs.map (toString ·.toNat))

private def wire (z : NatStorage width) : Option (NatStorageResult width) → String
  | none => s!"panic:{wireWords z.backing}"
  | some r =>
    let old := if r.reused then r.slice.backing else z.backing
    s!"{r.slice.length}:{r.slice.nilSlice}:{r.reused}:{wireWords r.slice.backing}:{wireWords old}"

def main : IO Unit := runTuple fun row => do
  let w :: length :: capacity :: nilSlice :: n :: value :: rest := row |
    throw (IO.userError "expected natural-number storage fixture")
  let width := w.toNat
  let storage ← (rest.take capacity.toNat).mapM (wordInput width)
  let x ← (rest.drop capacity.toNat).mapM (wordInput width)
  let z : NatStorage width := ⟨storage, length.toNat, nilSlice != 0⟩
  let scalar ← wordInput 64 value
  return String.intercalate "|" [wire z (natMake z n), wire z (some (natSet z x)),
    wire z (some (natSetWord z (BitVec.ofNat width scalar.toNat))),
    wire z (some (natSetUint64 z scalar)), wire z (some (natNorm z)),
    toString (natCmp (storage.take length.toNat) x)]
