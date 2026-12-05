import GoLean.Go.Doc.CollectValues

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat
private abbrev SymbolWrites := List (Option (List Bytes))

structure CollectTypeInput where
  name : Bytes
  consts : SymbolWrites
  vars : SymbolWrites
  funcs : SymbolWrites
  methods : SymbolWrites
  interfaceMethods : SymbolWrites
  structFields : SymbolWrites

private def following (result : CollectValuesResult)
    (run : Option (Option PackageSymbols) → CollectValuesResult) : CollectValuesResult :=
  if result.panicked then result else run result.receiver

private def stage (result : CollectValuesResult) (writes : SymbolWrites) : CollectValuesResult :=
  following result (fun receiver => collectValues receiver writes)

private def collectType (receiver : Option (Option PackageSymbols)) (typ : CollectTypeInput) :
    CollectValuesResult :=
  let named := collectValues receiver [some [typ.name]]
  let consts := stage named typ.consts
  let vars := stage consts typ.vars
  let funcs := stage vars typ.funcs
  let methods := stage funcs typ.methods
  let interfaceMethods := stage methods typ.interfaceMethods
  stage interfaceMethods typ.structFields

private def visitTypes (receiver : Option (Option PackageSymbols)) :
    List (Option CollectTypeInput) → CollectValuesResult
  | [] => ⟨false, receiver⟩
  | none :: _ => ⟨true, receiver⟩
  | some typ :: rest =>
    match receiver with
    | none => ⟨true, none⟩
    | some syms =>
      if ((syms.bind (· typ.name)).getD false) then visitTypes receiver rest
      else following (collectType receiver typ) (fun next => visitTypes next rest)

/-- Go 1.27.0, src/go/doc/doc.go:159–173. A true symbol suppresses the
    type's complete collection. A newly seen type is marked before
    dispatching its six stages in source order. The latter four
    delegates project their ordered symbol writes and a possible panic. -/
def collectTypes (receiver : Option (Option PackageSymbols))
    (types : List (Option CollectTypeInput)) : CollectValuesResult :=
  visitTypes receiver types

theorem collectTypes_skip (syms : PackageSymbols) (typ : CollectTypeInput)
    (types : List (Option CollectTypeInput)) (known : syms typ.name = some true) :
    collectTypes (some (some syms)) (some typ :: types) = collectTypes (some (some syms)) types := by
  simp [collectTypes, visitTypes, known]

/-- Every new type is marked before its six collection stages. No later
    stage or type runs once the first collection operation panics. -/
theorem collectTypes_dispatch (syms : PackageSymbols) (typ : CollectTypeInput)
    (types : List (Option CollectTypeInput)) (fresh : syms typ.name ≠ some true) :
    collectTypes (some (some syms)) (some typ :: types) =
      let marked : CollectValuesResult := ⟨false, some (some fun key =>
        if key = typ.name then some true else syms key)⟩
      let dispatched := [typ.consts, typ.vars, typ.funcs, typ.methods,
        typ.interfaceMethods, typ.structFields].foldl stage marked
      if dispatched.panicked then dispatched else collectTypes dispatched.receiver types := by
  have missing : (syms typ.name).getD false = false := by
    cases checked : syms typ.name with
    | none => rfl
    | some value => cases value <;> simp [checked] at fresh ⊢
  have mark : collectValues (some (some syms)) [some [typ.name]] =
      ⟨false, some (some fun key => if key = typ.name then some true else syms key)⟩ := by
    rw [collectValues_spec]
    change (⟨false, some (some fun key => if key ∈ [typ.name] then some true else syms key)⟩ :
      CollectValuesResult) = _
    simp only [List.mem_singleton]
  simp only [collectTypes, visitTypes, Option.bind_some, missing, Bool.false_eq_true, ↓reduceIte,
    collectType, mark, List.foldl_cons, List.foldl_nil, following]
  rfl

theorem collectTypes_nil (syms : Option PackageSymbols) (typ : CollectTypeInput)
    (types : List (Option CollectTypeInput)) :
    collectTypes none (some typ :: types) = ⟨true, none⟩ ∧
    collectTypes (some syms) (none :: types) = ⟨true, some syms⟩ ∧
    collectTypes (some none) (some typ :: types) = ⟨true, some none⟩ :=
  ⟨rfl, rfl, rfl⟩

end GoLean.Go.Doc
