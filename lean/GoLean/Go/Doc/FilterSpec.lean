import GoLean.Go.Doc.FilterExprList
import GoLean.Go.Doc.IdentList
import GoLean.Go.Doc.IsPredeclared
import GoLean.Go.Doc.LookupType
import GoLean.Go.Types.ObjectID

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

structure FilterValueSpec where
  rhs : Option (List FilterExprCell)
  rhsLength : Nat
  names : IdentView
  typ : Option Nat

structure FilterTypeSpec where
  name : Option Bytes
  typ : Option Nat

inductive FilterSpecInput
  | importSpec
  | valueSpec (spec : Option FilterValueSpec)
  | typeSpec (spec : Option FilterTypeSpec)
  | ignored

structure FilterSpecReader where
  types : Option (Option ReaderTypeMap)
  fresh : Nat

abbrev FilterSpecType (σ : Type) := Bool → Option Nat → Option Nat → σ → Bool × σ

structure FilterSpecResult (σ : Type) where
  keep : Option Bool
  rhs : Option (Nat × Option (List Nat))
  names : Option IdentView
  inserted : Option (Nat × NewNamedType)
  shadowed : Option Bytes
  state : σ

private def result (state : σ) (keep : Option Bool) : FilterSpecResult σ :=
  ⟨keep, none, none, none, none, state⟩

private def filterSpecNames (names : IdentView) (compact : Bool) : Option Bool × IdentView :=
  if compact then
    let (length, written) := filterIdentList names
    (length.map (· > 0), {written with length := length.getD names.length})
  else updateIdentList names

private def applyType (reader : FilterSpecReader) (filter : FilterSpecType σ)
    (parent typ : Option Nat) (r : FilterSpecResult σ) : FilterSpecResult σ :=
  let (failed, state) := filter reader.types.isSome parent typ r.state
  {r with keep := if failed then none else some true, state := state}

private def applyValueNames (reader : FilterSpecReader) (spec : FilterValueSpec)
    (filter : FilterSpecType σ) (state : σ) (exprs : FilterExprListResult) :
    FilterSpecResult σ :=
  match exprs.length with
  | none => {result state none with rhs := some (spec.rhsLength, exprs.backing), names := some spec.names}
  | some length =>
    let (visible, names) := filterSpecNames spec.names (length == 0 && spec.typ.isSome)
    let out := {result state visible with rhs := some (length, exprs.backing), names := some names}
    if visible == some true then applyType reader filter none spec.typ out else out

/-- Go 1.27.0, src/go/doc/exports.go:209–247. Filter RHS first, then
    choose compaction or underscore replacement from the resulting RHS
    length and type presence. Type declarations record a fresh owner
    before recursive filtering or shadow an unexported predeclared key. -/
def filterSpec (reader : FilterSpecReader) (input : FilterSpecInput) (state : σ)
    (composite : FilterComposite) (filter : FilterSpecType σ) : FilterSpecResult σ :=
  match input with
  | .importSpec => result state (some true)
  | .ignored => result state (some false)
  | .valueSpec none | .typeSpec none => result state none
  | .valueSpec (some spec) =>
    applyValueNames reader spec filter state (filterExprList spec.rhs spec.rhsLength true true composite)
  | .typeSpec (some spec) =>
    match spec.name with
    | none => result state none
    | some name =>
      if GoLean.Go.Types.ObjectID.isExported name then
        match lookupType name reader.types with
        | .error () => result state none
        | .ok .nil => applyType reader filter none spec.typ (result state (some true))
        | .ok (.existing id) => applyType reader filter (some id) spec.typ (result state (some true))
        | .ok (.inserted fresh) =>
          applyType reader filter (some reader.fresh) spec.typ
            {result state (some true) with inserted := some (reader.fresh, fresh)}
      else if isPredeclared name then
        if reader.types.isSome then {result state (some false) with shadowed := some name}
        else result state none
      else result state (some false)

theorem filterSpec_rhsPanic (reader : FilterSpecReader) (spec : FilterValueSpec) (state : σ)
    (composite : FilterComposite) (filter : FilterSpecType σ)
    (failure : (filterExprList spec.rhs spec.rhsLength true true composite).length = none) :
    filterSpec reader (.valueSpec (some spec)) state composite filter =
      ⟨none, some (spec.rhsLength, (filterExprList spec.rhs spec.rhsLength true true composite).backing),
        some spec.names, none, none, state⟩ := by
  simp [filterSpec, applyValueNames, failure, result]

theorem filterSpec_namesMode (reader : FilterSpecReader) (spec : FilterValueSpec) (state : σ)
    (composite : FilterComposite) (filter : FilterSpecType σ) (length : Nat)
    (success : (filterExprList spec.rhs spec.rhsLength true true composite).length = some length) :
    let names := if length = 0 ∧ spec.typ.isSome then
      let (kept, written) := filterIdentList spec.names
      (kept.map (· > 0), {written with length := kept.getD spec.names.length})
      else updateIdentList spec.names
    let filtered := if names.1 = some true then filter reader.types.isSome none spec.typ state
      else (false, state)
    filterSpec reader (.valueSpec (some spec)) state composite filter =
      ⟨if filtered.1 then none else names.1,
        some (length, (filterExprList spec.rhs spec.rhsLength true true composite).backing),
        some names.2, none, none, filtered.2⟩ := by
  simp only [filterSpec, applyValueNames, success, filterSpecNames, Bool.and_eq_true, beq_iff_eq,
    result]
  split <;> simp only [applyType] <;> split <;> simp_all
  rename_i retained
  rcases retained with ⟨count, found, positive⟩
  simp [found, positive]

theorem filterSpec_typeFresh (reader : FilterSpecReader) (spec : FilterTypeSpec) (state : σ)
    (composite : FilterComposite) (filter : FilterSpecType σ)
    (name : Bytes) (entry : NewNamedType)
    (named : spec.name = some name) (exported : GoLean.Go.Types.ObjectID.isExported name = true)
    (lookup : lookupType name reader.types = .ok (.inserted entry)) :
    let (failed, next) := filter reader.types.isSome (some reader.fresh) spec.typ state
    filterSpec reader (.typeSpec (some spec)) state composite filter =
      ⟨if failed then none else some true, none, none, some (reader.fresh, entry), none, next⟩ := by
  simp [filterSpec, named, exported, lookup, applyType, result]
  rfl

theorem filterSpec_shadowed (reader : FilterSpecReader) (spec : FilterTypeSpec) (state : σ)
    (composite : FilterComposite) (filter : FilterSpecType σ)
    (name : Bytes) (named : spec.name = some name)
    (hidden : GoLean.Go.Types.ObjectID.isExported name = false) (predeclared : isPredeclared name = true) :
    filterSpec reader (.typeSpec (some spec)) state composite filter =
      if reader.types.isSome then ⟨some false, none, none, none, some name, state⟩
      else ⟨none, none, none, none, none, state⟩ := by
  simp [filterSpec, named, hidden, predeclared, result]

end GoLean.Go.Doc
