import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.AndString

def main : IO Unit := runTuple fun row => do
  let wrap :: l :: r :: size :: bytes := row | throw (IO.userError "expected operand kinds and bytes")
  let input ← bytes.mapM (wordInput 8)
  let operand := fun (mode : Int) (value : List (BitVec 8)) =>
    if mode ≥ 4 then none else some (value, mode == wrap)
  let render := if wrap == 2 then GoLean.Go.Build.Constraint.orString
    else GoLean.Go.Build.Constraint.andString
  match render
      (operand l (input.take size.toNat)) (operand r (input.drop size.toNat)) with
  | .error _ => return "panic"
  | .ok rendered => return String.intercalate " " (rendered.map (fun b => toString (BitVec.toNat b)))
