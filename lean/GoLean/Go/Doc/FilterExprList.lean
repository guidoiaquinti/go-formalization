import Init.Data.List.TakeDrop

namespace GoLean.Go.Doc

structure ExprFilterCall where
  bytes : List Nat
  answer : Option Bool

inductive ExprFilterKey where
  | other
  | invalid
  | ident (call : ExprFilterCall)

structure FilterExprCell where
  identity : Nat
  /-- None is an ordinary expression or a direct composite. -/
  key : Option ExprFilterKey
  /-- The expression itself after a direct composite dispatch, or its
      value after a successful key check. -/
  composite : Option Nat

structure FilterExprStep where
  accepted : Option Bool
  calls : List (List Nat)
  delegates : List Nat

abbrev FilterComposite := Nat → Bool → Bool → Bool × List (List Nat)

private def filterExprKey (key : Option ExprFilterKey) (callback : Bool) :
    Option Bool × List (List Nat) :=
  match key with
  | some .invalid => (none, [])
  | some (.ident call) =>
    if callback then (call.answer, [call.bytes]) else (none, [])
  | _ => (some true, [])

private def filterExprStep (cell : FilterExprCell) (callback exported : Bool)
    (delegate : FilterComposite) : FilterExprStep :=
  let (accepted, calls) := filterExprKey cell.key callback
  match accepted, cell.composite with
  | some true, some composite =>
    let (ok, nested) := delegate composite callback exported
    ⟨if ok then some true else none, calls ++ nested, [composite]⟩
  | _, _ => ⟨accepted, calls, []⟩

private def scanFilterExprs (callback exported : Bool) (delegate : FilterComposite) :
    List FilterExprCell → Bool × List Nat × List (List Nat) × List Nat
  | [] => (true, [], [], [])
  | cell :: rest =>
    let step := filterExprStep cell callback exported delegate
    match step.accepted with
    | none => (false, [], step.calls, step.delegates)
    | some keep =>
      let (ok, retained, calls, observed) := scanFilterExprs callback exported delegate rest
      (ok, if keep then cell.identity :: retained else retained, step.calls ++ calls,
        step.delegates ++ observed)

structure FilterExprListResult where
  length : Option Nat
  backing : Option (List Nat)
  calls : List (List Nat)
  delegates : List Nat

/-- Go 1.27.0, src/go/doc/exports.go:37–55. The write index never exceeds
the read index; with a callback and composite delegate that leave the
outer input cells unchanged, future reads use the original suffix. -/
def filterExprList (backing : Option (List FilterExprCell)) (length : Nat)
    (callback exported : Bool) (delegate : FilterComposite) : FilterExprListResult :=
  let (ok, retained, calls, nested) := scanFilterExprs callback exported delegate ((backing.getD []).take length)
  ⟨if ok then some retained.length else none,
    backing.map (fun old => retained ++ (old.drop retained.length).map FilterExprCell.identity),
    calls, nested⟩

private def exprCompleted (callback exported : Bool) (delegate : FilterComposite)
    (cell : FilterExprCell) : Bool :=
  (filterExprStep cell callback exported delegate).accepted.isSome

private theorem scanFilterExprs_spec (cells : List FilterExprCell) (callback exported : Bool)
    (delegate : FilterComposite) :
    let completed := cells.takeWhile (exprCompleted callback exported delegate)
    let visited := completed ++ (cells.drop completed.length).take 1
    let steps := visited.map (fun cell => filterExprStep cell callback exported delegate)
    scanFilterExprs callback exported delegate cells =
      (cells.all (exprCompleted callback exported delegate),
       (completed.filter (fun cell => (filterExprStep cell callback exported delegate).accepted == some true)).map
         FilterExprCell.identity,
       steps.flatMap FilterExprStep.calls, steps.flatMap FilterExprStep.delegates) := by
  induction cells with
  | nil => rfl
  | cons cell rest ih =>
    cases seen : filterExprStep cell callback exported delegate with
    | mk accepted calls delegates =>
      cases accepted with
      | none => simp [scanFilterExprs, exprCompleted, seen]
      | some keep => cases keep <;> simp [scanFilterExprs, exprCompleted, seen, ih]

theorem filterExprList_spec (backing : Option (List FilterExprCell)) (length : Nat)
    (callback exported : Bool) (delegate : FilterComposite) :
    let cells := (backing.getD []).take length
    let completed := cells.takeWhile (exprCompleted callback exported delegate)
    let visited := completed ++ (cells.drop completed.length).take 1
    let steps := visited.map (fun cell => filterExprStep cell callback exported delegate)
    let retained := (completed.filter (fun cell =>
      (filterExprStep cell callback exported delegate).accepted == some true)).map FilterExprCell.identity
    filterExprList backing length callback exported delegate =
      ⟨if cells.all (exprCompleted callback exported delegate) then some retained.length else none,
        backing.map (fun old => retained ++ (old.drop retained.length).map FilterExprCell.identity),
        steps.flatMap FilterExprStep.calls, steps.flatMap FilterExprStep.delegates⟩ := by
  simp [filterExprList, scanFilterExprs_spec]

theorem filterExprList_rejected (identity composite : Nat) (name : List Nat)
    (exported : Bool) (delegate : FilterComposite) :
    filterExprList (some [⟨identity, some (.ident ⟨name, some false⟩), some composite⟩])
      1 true exported delegate = ⟨some 0, some [identity], [name], []⟩ := rfl

end GoLean.Go.Doc
