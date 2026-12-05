import GoLean.Go.Doc.FilterTypes

namespace GoLean.Go.Doc

structure PackageFilterInput where
  consts : FilterValueView
  vars : FilterValueView
  types : FilterTypeView
  funcs : FilterFuncView
  doc : List Nat

structure PackageFilterSlice where
  length : Nat
  identities : Option (List (Option Nat))

structure PackageFilterState where
  consts : PackageFilterSlice
  vars : PackageFilterSlice
  types : PackageFilterSlice
  funcs : PackageFilterSlice
  members : List (Option FilterTypeCell)
  doc : List Nat

structure PackageFilterOutcome where
  panicked : Bool
  state : Option PackageFilterState
  calls : List (List Nat)

private def identities (backing : Option (List (Option α))) (identity : α → Nat) :
    Option (List (Option Nat)) := backing.map (·.map (Option.map identity))

private def initialPackage (input : PackageFilterInput) : PackageFilterState :=
  ⟨⟨input.consts.length, identities input.consts.backing FilterValueCell.identity⟩,
    ⟨input.vars.length, identities input.vars.backing FilterValueCell.identity⟩,
    ⟨input.types.length, identities input.types.backing FilterTypeCell.identity⟩,
    ⟨input.funcs.length, identities input.funcs.backing FilterFuncCell.identity⟩,
    (input.types.backing.getD []).take input.types.length,
    input.doc⟩

private def valueSlice (before : FilterValueView) (step : FilterValueResult) : PackageFilterSlice :=
  ⟨step.length.getD before.length, identities step.backing FilterValueCell.identity⟩

private def typeSlice (before : FilterTypeView) (step : FilterTypeResult) : PackageFilterSlice :=
  ⟨step.length.getD before.length, step.backing⟩

private def funcSlice (before : FilterFuncView) (step : FilterFuncResult) : PackageFilterSlice :=
  ⟨step.length.getD before.length, identities step.backing FilterFuncCell.identity⟩

/-- Go 1.27.0, src/go/doc/filter.go:100–106. Each successful helper
    assigns its slice header. If it panics, its backing writes survive
    but its header is not assigned. Only a complete pass clears Doc. -/
def packageFilter (input : Option PackageFilterInput) (callback : Bool) : PackageFilterOutcome := Id.run do
  let some input := input | return ⟨true, none, []⟩
  let state := initialPackage input
  let c := filterValues input.consts callback
  let state := {state with consts := valueSlice input.consts c}
  if c.length.isNone then return ⟨true, some state, c.calls⟩
  let v := filterValues input.vars callback
  let state := {state with vars := valueSlice input.vars v}
  if v.length.isNone then return ⟨true, some state, c.calls ++ v.calls⟩
  let t := filterTypes input.types callback
  let state := {state with types := typeSlice input.types t, members := t.updated}
  if t.length.isNone then return ⟨true, some state, c.calls ++ v.calls ++ t.calls⟩
  let f := filterFuncs input.funcs callback
  let state := {state with funcs := funcSlice input.funcs f}
  if f.length.isNone then return ⟨true, some state, c.calls ++ v.calls ++ t.calls ++ f.calls⟩
  return ⟨false, some {state with doc := []}, c.calls ++ v.calls ++ t.calls ++ f.calls⟩

/-- The state consists of the completed prefix of the four helpers and
    the observable backing and member changes of a failing helper. -/
theorem packageFilter_spec (input : PackageFilterInput) (callback : Bool) :
    let original := initialPackage input
    let c := filterValues input.consts callback
    let v := filterValues input.vars callback
    let t := filterTypes input.types callback
    let f := filterFuncs input.funcs callback
    let cOK := c.length.isSome
    let vOK := cOK && v.length.isSome
    let tOK := vOK && t.length.isSome
    let complete := tOK && f.length.isSome
    packageFilter (some input) callback =
      ⟨!complete, some ⟨valueSlice input.consts c,
        if cOK then valueSlice input.vars v else original.vars,
        if vOK then typeSlice input.types t else original.types,
        if tOK then funcSlice input.funcs f else original.funcs,
        if vOK then t.updated else original.members,
        if complete then [] else original.doc⟩,
        c.calls ++ (if cOK then v.calls else []) ++
          (if vOK then t.calls else []) ++ (if tOK then f.calls else [])⟩ := by
  cases hc : (filterValues input.consts callback).length <;>
    cases hv : (filterValues input.vars callback).length <;>
    cases ht : (filterTypes input.types callback).length <;>
    cases hf : (filterFuncs input.funcs callback).length <;>
    simp [packageFilter, hc, hv, ht, hf]

theorem packageFilter_nil (callback : Bool) :
    packageFilter none callback = ⟨true, none, []⟩ := rfl

end GoLean.Go.Doc
