import GoLean.Go.Doc.MatchDecl
import GoLean.Go.Doc.FilterValues
import GoLean.Go.Doc.FilterFuncs

namespace GoLean.Go.Doc

structure FilterTypeCell where
  identity : Nat
  declaration : Option (List MatchDeclSpec)
  consts : FilterValueView
  vars : FilterValueView
  funcs : FilterFuncView
  methods : FilterFuncView

structure FilterTypeView where
  length : Nat
  backing : Option (List (Option FilterTypeCell))

structure FilterTypeResult where
  length : Option Nat
  backing : Option (List (Option Nat))
  updated : List (Option FilterTypeCell)
  calls : List (List Nat)

private def finishValues (old : FilterValueView) (step : FilterValueResult) : FilterValueView :=
  ⟨step.length.getD old.length, step.backing⟩

private def finishFuncs (old : FilterFuncView) (step : FilterFuncResult) : FilterFuncView :=
  ⟨step.length.getD old.length, step.backing⟩

private def filterTypeMembers (cell : FilterTypeCell) (callback : Bool) :
    Option Bool × FilterTypeCell × List (List Nat) := Id.run do
  let c := filterValues cell.consts callback
  let cell := {cell with consts := finishValues cell.consts c}
  let some nc := c.length | return (none, cell, c.calls)
  let v := filterValues cell.vars callback
  let cell := {cell with vars := finishValues cell.vars v}
  let some nv := v.length | return (none, cell, c.calls ++ v.calls)
  let f := filterFuncs cell.funcs callback
  let cell := {cell with funcs := finishFuncs cell.funcs f}
  let some nf := f.length | return (none, cell, c.calls ++ v.calls ++ f.calls)
  let m := filterFuncs cell.methods callback
  let cell := {cell with methods := finishFuncs cell.methods m}
  let some nm := m.length | return (none, cell, c.calls ++ v.calls ++ f.calls ++ m.calls)
  return (some (nc + nv + nf + nm > 0), cell, c.calls ++ v.calls ++ f.calls ++ m.calls)

private def filterTypeStep (cell : Option FilterTypeCell) (callback : Bool) :
    Option Bool × Option FilterTypeCell × List (List Nat) :=
  match cell with
  | none => (none, none, [])
  | some cell =>
    let (result, calls) := matchDecl cell.declaration callback
    match result with
    | .error () => (none, some cell, calls)
    | .ok true => (some true, some cell, calls)
    | .ok false =>
      let (accepted, output, further) := filterTypeMembers cell callback
      (accepted, some output, calls ++ further)

private def typeScan (callback : Bool) : List (Option FilterTypeCell) →
    Bool × List (Option Nat) × List (Option FilterTypeCell) × List (List Nat)
  | [] => (true, [], [], [])
  | cell :: rest =>
    let (decision, updated, calls) := filterTypeStep cell callback
    match decision with
    | none => (false, [], updated :: rest, calls)
    | some keep =>
      let (ok, kept, further, trace) := typeScan callback rest
      (ok, if keep then cell.map FilterTypeCell.identity :: kept else kept, updated :: further, calls ++ trace)

/-- Go 1.27.0, src/go/doc/filter.go:76–96. Type records and their
nested member views have independent storage. Inner backing writes on
failure are committed but the failed slice header assignment is skipped. -/
def filterTypes (view : FilterTypeView) (callback : Bool) : FilterTypeResult :=
  let (ok, kept, updated, calls) := typeScan callback ((view.backing.getD []).take view.length)
  ⟨if ok then some kept.length else none,
    view.backing.map (fun old => kept ++ (old.drop kept.length).map (Option.map FilterTypeCell.identity)),
    updated, calls⟩

private def completedType (callback : Bool) (cell : Option FilterTypeCell) : Bool :=
  (filterTypeStep cell callback).1.isSome

private theorem typeScan_spec (callback : Bool) (cells : List (Option FilterTypeCell)) :
    let completed := cells.takeWhile (completedType callback)
    let rest := cells.drop completed.length
    let steps := (completed ++ rest.take 1).map (fun cell => filterTypeStep cell callback)
    typeScan callback cells =
      (cells.all (completedType callback),
       (completed.filter (fun cell => (filterTypeStep cell callback).1 == some true)).map (Option.map FilterTypeCell.identity),
       steps.map (fun step => step.2.1) ++ rest.drop 1,
       steps.flatMap (fun step => step.2.2)) := by
  induction cells with
  | nil => rfl
  | cons cell rest ih =>
    cases seen : filterTypeStep cell callback with
    | mk decision pair =>
      rcases pair with ⟨updated, trace⟩
      cases decision with
      | none => simp [typeScan, completedType, seen]
      | some keep =>
        cases keep <;> simp [typeScan, completedType, seen, ih]

theorem filterTypes_spec (view : FilterTypeView) (callback : Bool) :
    let cells := (view.backing.getD []).take view.length
    let completed := cells.takeWhile (completedType callback)
    let rest := cells.drop completed.length
    let kept := (completed.filter (fun cell => (filterTypeStep cell callback).1 == some true)).map
      (Option.map FilterTypeCell.identity)
    let steps := (completed ++ rest.take 1).map (fun cell => filterTypeStep cell callback)
    filterTypes view callback =
      ⟨if cells.all (completedType callback) then some kept.length else none,
        view.backing.map (fun old => kept ++ (old.drop kept.length).map (Option.map FilterTypeCell.identity)),
        steps.map (fun step => step.2.1) ++ rest.drop 1,
        steps.flatMap (fun step => step.2.2)⟩ := by
  simp [filterTypes, typeScan_spec]

theorem filterTypes_directMatch (cell : FilterTypeCell) (callback : Bool) (trace : List (List Nat))
    (hit : matchDecl cell.declaration callback = (.ok true, trace)) :
    filterTypes ⟨1, some [some cell]⟩ callback =
      ⟨some 1, some [some cell.identity], [some cell], trace⟩ := by
  simp [filterTypes, typeScan, filterTypeStep, hit]

theorem filterTypes_varPanic (cell : FilterTypeCell) (callback : Bool)
    (trace : List (List Nat)) (constLength : Nat)
    (miss : matchDecl cell.declaration callback = (.ok false, trace))
    (constsDone : (filterValues cell.consts callback).length = some constLength)
    (varsFailed : (filterValues cell.vars callback).length = none) :
    let consts := filterValues cell.consts callback
    let vars := filterValues cell.vars callback
    filterTypes ⟨1, some [some cell]⟩ callback =
      ⟨none, some [some cell.identity],
        [some {cell with consts := ⟨constLength, consts.backing⟩,
                         vars := ⟨cell.vars.length, vars.backing⟩}],
        trace ++ consts.calls ++ vars.calls⟩ := by
  simp [filterTypes, typeScan, filterTypeStep, miss, filterTypeMembers, finishValues,
    constsDone, varsFailed, List.append_assoc]

end GoLean.Go.Doc
