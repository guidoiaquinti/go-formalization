import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.OrArg

def main : IO Unit := runTuple fun row => do
  let parent :: mode :: bytes := row | throw (IO.userError "expected operand kind")
  let rendered ← bytes.mapM (wordInput 8)
  let operand := if mode ≥ 4 then none else some (rendered, mode == parent)
  let render := if parent == 2 then GoLean.Go.Build.Constraint.orArg
    else GoLean.Go.Build.Constraint.andArg
  match render operand with
  | .error _ => return "panic"
  | .ok result => return String.intercalate " " ("ok" :: result.map (fun b => toString b.toNat))
