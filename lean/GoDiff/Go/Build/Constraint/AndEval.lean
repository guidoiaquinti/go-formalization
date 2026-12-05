import GoDiff.Math.Bits.Tuple
import GoLean.Go.Build.Constraint.AndEval

open GoLean.Go.Build.Constraint

def main : IO Unit := runTuple fun row => do
  let [l, r] := row | throw (IO.userError "expected left and right outcomes")
  let child (id : Nat) (mode : Int) (_ : Unit) : List Nat × Except Unit Bool :=
    ([id], if mode == 2 then .error () else .ok (mode == 1))
  let render (seen : List Nat) (outcome : Except Unit Bool) :=
    let result := match outcome with
      | .error _ => "panic"
      | .ok b => toString b
    String.intercalate " " (result :: seen.map toString)
  let (andSeen, andResult) := andEval (child 0 l) (child 1 r)
  let (orSeen, orResult) := orEval (child 0 l) (child 1 r)
  return s!"{render andSeen andResult}|{render orSeen orResult}"
