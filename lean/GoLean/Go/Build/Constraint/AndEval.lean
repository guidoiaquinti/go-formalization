namespace GoLean.Go.Build.Constraint

/-- Both operators evaluate their children in order before combining values. -/
private def binaryEval (combine : Bool → Bool → Bool) (left right : Unit → List Nat × Except Unit Bool) :
    List Nat × Except Unit Bool :=
  let (seen, x) := left ()
  match x with
  | .error e => (seen, .error e)
  | .ok a =>
    let (more, y) := right ()
    (seen ++ more, y.map (fun b => combine a b))

/-- Go 1.27.0 go/build/constraint/expr.go:86–91. -/
def andEval := binaryEval (· && ·)

/-- Go 1.27.0 go/build/constraint/expr.go:116–121. -/
def orEval := binaryEval (· || ·)

theorem orEval_trueEvaluatesRight (seen : List Nat)
    (right : Unit → List Nat × Except Unit Bool) :
    orEval (fun _ => (seen, .ok true)) right =
      (seen ++ (right ()).1, (right ()).2.map (fun _ => true)) := rfl

theorem orEval_leftPanic (seen : List Nat)
    (right : Unit → List Nat × Except Unit Bool) :
    orEval (fun _ => (seen, .error ())) right = (seen, .error ()) := rfl

theorem andEval_falseEvaluatesRight (seen : List Nat)
    (right : Unit → List Nat × Except Unit Bool) :
    andEval (fun _ => (seen, .ok false)) right =
      (seen ++ (right ()).1, (right ()).2.map (fun _ => false)) := by rfl

theorem andEval_leftPanic (seen : List Nat)
    (right : Unit → List Nat × Except Unit Bool) :
    andEval (fun _ => (seen, .error ())) right = (seen, .error ()) := rfl

theorem andEval_trueEvaluatesRight (seen : List Nat)
    (right : Unit → List Nat × Except Unit Bool) :
    andEval (fun _ => (seen, .ok true)) right =
      (seen ++ (right ()).1, (right ()).2) := by
  unfold andEval binaryEval
  cases right () with
  | mk more result => cases result <;> rfl

theorem orEval_falseEvaluatesRight (seen : List Nat)
    (right : Unit → List Nat × Except Unit Bool) :
    orEval (fun _ => (seen, .ok false)) right =
      (seen ++ (right ()).1, (right ()).2) := by
  unfold orEval binaryEval
  cases right () with
  | mk more result => cases result <;> rfl

end GoLean.Go.Build.Constraint
