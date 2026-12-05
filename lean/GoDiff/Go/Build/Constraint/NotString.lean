import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.NotString

def main : IO Unit := runTuple fun row => do
  let mode :: bytes := row | throw (IO.userError "expected child kind and bytes")
  let child ← bytes.mapM (wordInput 8)
  match GoLean.Go.Build.Constraint.notString
      (if mode ≥ 4 then none else some (child, mode == 2 || mode == 3)) with
  | .error _ => return "panic"
  | .ok rendered =>
    return String.intercalate " " (rendered.map (fun b => toString (BitVec.toNat b)))
