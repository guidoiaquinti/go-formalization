namespace GoLean.Go.Doc

private abbrev Bytes := List Nat
abbrev PackageSymbols := Bytes → Option Bool

structure CollectValuesResult where
  panicked : Bool
  /-- Outer none is a nil Package; inner none is an uninitialized syms. -/
  receiver : Option (Option PackageSymbols)

private def insertValueNames : List Bytes → PackageSymbols → PackageSymbols
  | [], syms => syms
  | name :: rest, syms =>
    insertValueNames rest (fun key => if key = name then some true else syms key)

private def visitValues (receiver : Option (Option PackageSymbols)) :
    List (Option (List Bytes)) → CollectValuesResult
  | [] => ⟨false, receiver⟩
  | none :: _ => ⟨true, receiver⟩
  | some [] :: rest => visitValues receiver rest
  | some (name :: names) :: rest =>
    match receiver with
    | some (some syms) =>
      visitValues (some (some (insertValueNames (name :: names) syms))) rest
    | _ => ⟨true, receiver⟩

/-- Go 1.27.0, src/go/doc/doc.go:151–157. Traverse value declarations
    in order and set the exact byte name keys on the existing map.
    Nil values and writes against a nil receiver or map panic. -/
def collectValues (receiver : Option (Option PackageSymbols))
    (values : List (Option (List Bytes))) : CollectValuesResult :=
  visitValues receiver values

private theorem insertValueNames_lookup (names : List Bytes) (syms : PackageSymbols) (key : Bytes) :
    insertValueNames names syms key = if key ∈ names then some true else syms key := by
  induction names generalizing syms with
  | nil => simp [insertValueNames]
  | cons name tail ih =>
    rw [insertValueNames, ih]
    by_cases h : key = name <;> by_cases appears : key ∈ tail <;>
      simp [h, appears]

private def valuesPrefix (values : List (Option (List Bytes))) : List (Option (List Bytes)) :=
  values.takeWhile Option.isSome

private theorem visitValues_spec (syms : PackageSymbols) (values : List (Option (List Bytes))) :
    let prefixNames := ((valuesPrefix values).filterMap id).flatten
    visitValues (some (some syms)) values =
      ⟨values.any Option.isNone,
        some (some fun key => if key ∈ prefixNames then some true else syms key)⟩ := by
  induction values generalizing syms with
  | nil => simp [visitValues, valuesPrefix]
  | cons value tail ih =>
    cases value with
    | none => simp [visitValues, valuesPrefix]
    | some names =>
      cases names with
      | nil =>
        simp only [visitValues, ih, valuesPrefix, List.takeWhile_cons, Option.isSome_some,
          ↓reduceIte, List.filterMap_cons, id_eq, List.flatten_cons, List.nil_append,
          List.any_cons, Option.isNone_some, Bool.false_or]
        rfl
      | cons name names =>
        simp only [visitValues, ih, valuesPrefix, List.takeWhile_cons, Option.isSome_some, ↓reduceIte,
          List.filterMap_cons, id_eq, List.flatten_cons, List.any_cons, Option.isNone_some, Bool.false_or]
        congr 3
        funext key
        change (if key ∈ ((List.takeWhile Option.isSome tail).filterMap id).flatten then some true
          else insertValueNames (name :: names) syms key) = _
        rw [insertValueNames_lookup]
        by_cases present : key ∈ name :: names <;>
          by_cases later : key ∈ ((List.takeWhile Option.isSome tail).filterMap id).flatten <;>
          simp only [List.mem_append, present, later, true_or, false_or, or_true, ↓reduceIte]

/-- Every name before the first nil value is set to true, exactly by
    byte key. Other bindings and all completed writes survive. -/
theorem collectValues_spec (syms : PackageSymbols) (values : List (Option (List Bytes))) :
    let prefixNames := ((valuesPrefix values).filterMap id).flatten
    collectValues (some (some syms)) values =
      ⟨values.any Option.isNone,
        some (some fun key => if key ∈ prefixNames then some true else syms key)⟩ :=
  visitValues_spec syms values

theorem collectValues_missingMap (receiver : Option (Option PackageSymbols))
    (values : List (Option (List Bytes)))
    (missing : receiver = none ∨ receiver = some none) :
    collectValues receiver values = ⟨!(values.all (fun value => value == some [])), receiver⟩ := by
  induction values with
  | nil => rfl
  | cons value rest ih =>
    cases value with
    | none => rfl
    | some names =>
      cases names with
      | nil => exact ih
      | cons name names => rcases missing with rfl | rfl <;> rfl

end GoLean.Go.Doc
