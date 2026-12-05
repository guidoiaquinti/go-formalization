import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.TagEval

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let receiver :: mode :: bytes := row | throw (IO.userError "expected tag profile")
  let tag ← bytes.mapM (wordInput 8)
  let callback := fun value =>
    if value != tag || mode == 2 then .error () else .ok (mode == 1)
  let stored := if receiver == 1 then some tag else none
  let evaluate := tagEval stored
  let predicate := if mode == 3 then none else some callback
  let render : Except Unit Bool → String
    | .error _ => "panic"
    | .ok value => toString value
  let child := if receiver == 1 then some evaluate else none
  let text := match tagString stored with
    | .error _ => "panic"
    | .ok value => String.intercalate " " ("tag" :: value.map (fun (b : BitVec 8) => toString b.toNat))
  return s!"{render (evaluate predicate)} {render (notEval child predicate)} {text}"
