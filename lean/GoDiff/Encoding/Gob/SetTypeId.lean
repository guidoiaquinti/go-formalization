import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.SetTypeId

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [size, tag, raw] := row | throw (IO.userError "expected table length, pointer tag and ID")
  let table := List.range size.toNat
  let incoming := if tag < 0 then none else some (⟨size.toNat, BitVec.ofInt 32 raw⟩ : LocalTypeID)
  let (result, updated) := gobSetTypeId incoming table
  return match result with
    | none => s!"panic {updated.length}"
    | some entry => s!"{entry.value.toInt} {updated.length} {(updated.getLast? == some entry.identity).toNat}"
