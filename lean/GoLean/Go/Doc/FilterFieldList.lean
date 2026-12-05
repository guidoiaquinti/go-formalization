import GoLean.Go.Doc.IdentList
import GoLean.Go.Doc.ReaderHelpers

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

structure FilterField where
  identity : Nat
  names : IdentView

structure FieldListView where
  backing : Option (List (Option FilterField))
  length : Nat

structure FieldFilterDelegates (σ : Type) where
  recordAnonymous : Bool → Option Nat → Nat → σ → Option Bytes × σ
  remember : Bool → Nat → Bytes → σ → Bool × σ
  filterType : Bool → Nat → σ → Bool × σ

structure FilterFieldListResult (σ : Type) where
  panicked : Bool
  removed : Option Bool
  length : Option Nat
  backing : Option (List (Option Nat))
  fields : List (Option FilterField)
  state : σ

private structure FieldStep (σ : Type) where
  keep : Option Bool
  removedName : Bool
  field : Option FilterField
  state : σ

private def filterKept (receiver : Bool) (d : FieldFilterDelegates σ) (field : FilterField)
    (removed : Bool) (state : σ) : FieldStep σ :=
  let (failed, next) := d.filterType receiver field.identity state
  ⟨if failed then none else some true, removed, some field, next⟩

private def filterFieldStep (receiver : Bool) (parent interface : Option Nat)
    (d : FieldFilterDelegates σ) (field : Option FilterField) (state : σ) : FieldStep σ :=
  match field with
  | none => ⟨none, false, none, state⟩
  | some field =>
    if field.names.length == 0 then
      let (recorded, next) := d.recordAnonymous receiver parent field.identity state
      match recorded with
      | none => ⟨none, false, some field, next⟩
      | some name =>
        if name.isEmpty then
          if interface.isSome then filterKept receiver d field false next
          else ⟨some false, false, some field, next⟩
        else if GoLean.Go.Types.ObjectID.isExported name then filterKept receiver d field false next
        else
          match interface with
          | some owner =>
            if predeclaredNameBytes.contains name then
              let (failed, next) := d.remember receiver owner name next
              if failed then ⟨none, false, some field, next⟩ else filterKept receiver d field false next
            else ⟨some false, false, some field, next⟩
          | none => ⟨some false, false, some field, next⟩
    else
      let (length, written) := filterIdentList field.names
      match length with
      | none => ⟨none, false, some {field with names := written}, state⟩
      | some length =>
        let updated := {field with names := {written with length := length}}
        let removed := length < field.names.length
        if length == 0 then ⟨some false, removed, some updated, state⟩
        else filterKept receiver d updated removed state

private structure FieldScan (σ : Type) where
  failed : Bool
  namesRemoved : Bool
  kept : List (Option Nat)
  fields : List (Option FilterField)
  state : σ

private def scanFields (receiver : Bool) (parent interface : Option Nat)
    (d : FieldFilterDelegates σ) : List (Option FilterField) → σ → FieldScan σ
  | [], state => ⟨false, false, [], [], state⟩
  | field :: rest, state =>
    let step := filterFieldStep receiver parent interface d field state
    match step.keep with
    | none => ⟨true, step.removedName, [], step.field :: rest, step.state⟩
    | some keep =>
      let tail := scanFields receiver parent interface d rest step.state
      ⟨tail.failed, step.removedName || tail.namesRemoved,
        if keep then step.field.map FilterField.identity :: tail.kept else tail.kept,
        step.field :: tail.fields, tail.state⟩

/-- Go 1.27.0, src/go/doc/exports.go:107–157. Field and name slices
    compact their own original backing cells. The outer slice length
    is committed only on success. Recorder, remember, and recursive
    type filtering receive their exact arguments as stateful delegates. -/
def filterFieldList (receiver : Bool) (parent interface : Option Nat) (view : Option FieldListView)
    (state : σ) (d : FieldFilterDelegates σ) : FilterFieldListResult σ :=
  match view with
  | none => ⟨false, some false, none, none, [], state⟩
  | some view =>
    let scan := scanFields receiver parent interface d ((view.backing.getD []).take view.length) state
    ⟨scan.failed, if scan.failed then none else some (scan.namesRemoved || scan.kept.length < view.length),
      some (if scan.failed then view.length else scan.kept.length),
      view.backing.map (fun old => scan.kept ++ (old.drop scan.kept.length).map (Option.map FilterField.identity)),
      scan.fields, scan.state⟩

theorem filterFieldList_nil (receiver : Bool) (parent interface : Option Nat)
    (state : σ) (d : FieldFilterDelegates σ) :
    filterFieldList receiver parent interface none state d =
      ⟨false, some false, none, none, [], state⟩ := rfl

theorem filterFieldList_scan (receiver : Bool) (parent interface : Option Nat)
    (view : FieldListView) (state : σ) (d : FieldFilterDelegates σ) :
    let scan := scanFields receiver parent interface d ((view.backing.getD []).take view.length) state
    let original := view.backing.map (List.map (Option.map FilterField.identity))
    let projected := filterFieldList receiver parent interface (some view) state d
    projected.state = scan.state ∧ projected.fields = scan.fields ∧
      projected.backing = original.map (fun old => scan.kept ++ old.drop scan.kept.length) ∧
      (if scan.failed then projected.length = some view.length ∧ projected.removed = none
       else projected.length = some scan.kept.length ∧ projected.removed =
         some (scan.namesRemoved || scan.kept.length < view.length)) := by
  simp [filterFieldList, Function.comp_def]
  split <;> simp_all

theorem filterFieldList_predeclared (receiver : Bool) (parent : Option Nat) (owner : Nat)
    (field : FilterField) (state next : σ) (d : FieldFilterDelegates σ) (name : Bytes)
    (anonymous : field.names.length = 0)
    (recorded : d.recordAnonymous receiver parent field.identity state = (some name, next))
    (nonempty : name ≠ []) (unexported : GoLean.Go.Types.ObjectID.isExported name = false)
    (predeclared : predeclaredNameBytes.contains name = true) :
    let view : FieldListView := ⟨some [some field], 1⟩
    let remembered := d.remember receiver owner name next
    let filtered := d.filterType receiver field.identity remembered.2
    filterFieldList receiver parent (some owner) (some view) state d =
      if remembered.1 then ⟨true, none, some 1, some [some field.identity], [some field], remembered.2⟩
      else if filtered.1 then ⟨true, none, some 1, some [some field.identity], [some field], filtered.2⟩
      else ⟨false, some false, some 1, some [some field.identity], [some field], filtered.2⟩ := by
  simp only [filterFieldList, List.take_succ_cons, List.take_zero, Option.getD_some, scanFields,
    filterFieldStep, anonymous, beq_self_eq_true, ↓reduceIte, recorded, List.isEmpty_eq_false_iff.mpr nonempty,
    Bool.false_eq_true, unexported, predeclared, filterKept]
  cases rem : d.remember receiver owner name next with
  | mk failed after =>
    cases later : d.filterType receiver field.identity after with
    | mk failedLater done =>
      cases failed <;> cases failedLater <;> simp [rem, later]

end GoLean.Go.Doc
