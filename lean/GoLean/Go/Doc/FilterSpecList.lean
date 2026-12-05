import GoLean.Go.Doc.ASTHelpers
import GoLean.Go.Doc.HasExportedName

namespace GoLean.Go.Doc

structure ListValueSpec where
  names : List (Option IdentifierName)
  position : Option Int
  hasValues : Bool
  typ : Option ConstTypeExpr
  copied : Bool

inductive ListSpec where
  | value (identity : Nat) (specification : ListValueSpec)
  | other (identity : Nat)

private def ListSpec.identity : ListSpec → Nat
  | .value id _ | .other id => id

private def copyExpression : ConstTypeCopy → ConstTypeExpr
  | .ident ident => .ident (some ident)
  | .selector qualifier selected => .selector (some (some (some qualifier), some selected))

private def annotateConst (prior : Option ConstTypeExpr) (spec : ListValueSpec) :
    Except Unit ListValueSpec :=
  match spec.typ, spec.hasValues, prior with
  | none, false, some typ => do
    let some position := spec.position | throw ()
    let copied ← copyConstType typ position
    return {spec with typ := copied.map copyExpression, copied := copied.isSome}
  | _, _, _ => .ok spec

private def prepareConst (prior : Option ConstTypeExpr) : List ListSpec → Bool × List ListSpec
  | [] => (false, [])
  | .other id :: rest => (true, .other id :: rest)
  | .value id spec :: rest =>
    match annotateConst prior spec with
    | .error () => (true, .value id spec :: rest)
    | .ok updated =>
      match hasExportedName updated.names with
      | .error () => (true, .value id updated :: rest)
      | .ok exported =>
        let (failed, following) := prepareConst (if exported then none else updated.typ) rest
        (failed, .value id updated :: following)

private def compactSpecs (filter : ListSpec → Option Bool) : List ListSpec → Bool × List Nat
  | [] => (false, [])
  | head :: rest =>
    match filter head with
    | none => (true, [])
    | some keep =>
      let (failed, tail) := compactSpecs filter rest
      (failed, if keep then head.identity :: tail else tail)

structure FilterSpecListResult where
  panicked : Bool
  length : Nat
  backing : Option (List Nat)
  prepared : List ListSpec

/-- Go 1.27.0, src/go/doc/exports.go:269–297. Constant propagation
    precedes compaction. The delegated filterSpec decision is queried
    on each prepared spec and can panic, retaining earlier slot writes.
    Distinct spec occurrences are projected before delegate mutations. -/
def filterSpecList (constant : Bool) (backing : Option (List ListSpec)) (length : Nat)
    (filter : ListSpec → Option Bool) : FilterSpecListResult :=
  let visible := (backing.getD []).take length
  let (failed, prepared) := if constant then prepareConst none visible else (false, visible)
  if failed then ⟨true, length, backing.map (List.map ListSpec.identity), prepared⟩
  else
    let (panicked, kept) := compactSpecs filter prepared
    ⟨panicked, if panicked then length else kept.length,
      backing.map (fun old => kept ++ (old.drop kept.length).map ListSpec.identity), prepared⟩

private theorem compactSpecs_spec (filter : ListSpec → Option Bool) (specs : List ListSpec) :
    let completed := specs.takeWhile (fun spec => (filter spec).isSome)
    compactSpecs filter specs =
      (specs.any (fun spec => (filter spec).isNone),
        (completed.filter (fun spec => filter spec == some true)).map ListSpec.identity) := by
  induction specs with
  | nil => rfl
  | cons spec rest ih =>
    cases result : filter spec with
    | none => simp [compactSpecs, result]
    | some keep => cases keep <;> simp [compactSpecs, result, ih]

theorem filterSpecList_compaction (constant : Bool) (backing : Option (List ListSpec)) (length : Nat)
    (filter : ListSpec → Option Bool) (prepared : List ListSpec)
    (ready : (if constant then prepareConst none ((backing.getD []).take length)
      else (false, (backing.getD []).take length)) = (false, prepared)) :
    let completed := prepared.takeWhile (fun spec => (filter spec).isSome)
    let kept := (completed.filter (fun spec => filter spec == some true)).map ListSpec.identity
    let failed := prepared.any (fun spec => (filter spec).isNone)
    filterSpecList constant backing length filter =
      ⟨failed, if failed then length else kept.length,
        backing.map (fun old => kept ++ (old.drop kept.length).map ListSpec.identity), prepared⟩ := by
  simp [filterSpecList, ready, compactSpecs_spec]

theorem filterSpecList_propagationPanic (backing : Option (List ListSpec)) (length : Nat)
    (filter : ListSpec → Option Bool) (prepared : List ListSpec)
    (failed : prepareConst none ((backing.getD []).take length) = (true, prepared)) :
    filterSpecList true backing length filter =
      ⟨true, length, backing.map (List.map ListSpec.identity), prepared⟩ := by
  simp [filterSpecList, failed]

private theorem prepareConst_first (previous : ConstTypeExpr) (id : Nat) (spec : ListValueSpec)
    (rest : List ListSpec) (position : Int) (copied : ConstTypeCopy) (exported : Bool)
    (implicitType : spec.typ = none) (noValues : spec.hasValues = false)
    (knownPos : spec.position = some position)
    (copy : copyConstType previous position = .ok (some copied))
    (seen : hasExportedName spec.names = .ok exported) :
    let updated := {spec with typ := some (copyExpression copied), copied := true}
    let trailing := prepareConst (if exported then none else updated.typ) rest
    prepareConst (some previous) (.value id spec :: rest) =
      (trailing.1, .value id updated :: trailing.2) := by
  simp [prepareConst, annotateConst, implicitType, noValues, knownPos, copy, seen, bind,
    Except.bind, pure, Pure.pure, Except.pure]

/-- An unexported typed declaration can pass a fresh type to the next
    implicit constant. If that constant is exported, it resets the
    predecessor state before processing any later declarations. -/
theorem filterSpecList_propagates (first second : ListValueSpec) (left right : Nat)
    (previous : ConstTypeExpr) (location : Int) (copied : ConstTypeCopy)
    (rest : List ListSpec) (filter : ListSpec → Option Bool)
    (explicit : first.typ = some previous) (hidden : hasExportedName first.names = .ok false)
    (implicitType : second.typ = none) (noValues : second.hasValues = false)
    (knownPos : second.position = some location)
    (copy : copyConstType previous location = .ok (some copied))
    (exported : hasExportedName second.names = .ok true) :
    let entries := .value left first :: .value right second :: rest
    let updated := {second with typ := some (copyExpression copied), copied := true}
    let expected := .value left first :: .value right updated :: (prepareConst none rest).2
    (filterSpecList true (some entries) entries.length filter).prepared = expected := by
  have inherited := prepareConst_first previous right second rest location copied true
    implicitType noValues knownPos copy exported
  have head : prepareConst none (.value left first :: .value right second :: rest) =
      let tail := prepareConst (some previous) (.value right second :: rest)
      (tail.1, .value left first :: tail.2) := by
    rw [prepareConst]
    simp only [annotateConst, explicit, hidden, Bool.false_eq_true, ↓reduceIte]
  simp only [filterSpecList, Option.getD_some, List.take_length, ↓reduceIte, head, inherited]
  split <;> rfl

end GoLean.Go.Doc
