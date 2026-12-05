import GoLean.Go.Doc.CollectValues

namespace GoLean.Go.Doc

private abbrev Bytes := List Nat

structure CollectFuncInput where
  name : Bytes
  recv : Bytes

private def trimReceiverStar : Bytes → Bytes
  | 42 :: rest => rest
  | bytes => bytes

private def functionKey (f : CollectFuncInput) : Bytes :=
  if f.recv.isEmpty then f.name
  else ((trimReceiverStar f.recv).takeWhile (· != 91)) ++ 46 :: f.name

private def functionWrites (funcs : List (Option CollectFuncInput)) : List (Option (List Bytes)) :=
  funcs.map (Option.map (fun f => [functionKey f]))

/-- Go 1.27.0, src/go/doc/doc.go:175–187. For each nonnil function,
    derive the key from the exact receiver and name bytes and use
    the existing symbol insertion model. -/
def collectFuncs (receiver : Option (Option PackageSymbols))
    (funcs : List (Option CollectFuncInput)) : CollectValuesResult :=
  collectValues receiver (functionWrites funcs)

private theorem writesPrefix (funcs : List (Option CollectFuncInput)) :
    ((((functionWrites funcs).takeWhile Option.isSome).filterMap id).flatten) =
      ((funcs.takeWhile Option.isSome).filterMap id).map functionKey := by
  induction funcs with
  | nil => rfl
  | cons f rest ih =>
    cases f with
    | none => rfl
    | some f =>
      simp only [functionWrites, List.map_cons, Option.map_some, List.takeWhile_cons,
        Option.isSome_some, ↓reduceIte, List.filterMap_cons, id_eq, List.flatten_cons,
        List.singleton_append]
      rw [← functionWrites, ih]

private theorem writesPanic (funcs : List (Option CollectFuncInput)) :
    (functionWrites funcs).any Option.isNone = funcs.any Option.isNone := by
  induction funcs with
  | nil => rfl
  | cons f rest ih =>
    cases f with
    | none => rfl
    | some f => exact ih

/-- Every function before the first nil entry contributes its exact
    normalized key. All earlier bindings not matching a key are retained. -/
theorem collectFuncs_spec (syms : PackageSymbols) (funcs : List (Option CollectFuncInput)) :
    let keys := ((funcs.takeWhile Option.isSome).filterMap id).map functionKey
    collectFuncs (some (some syms)) funcs =
      ⟨funcs.any Option.isNone, some (some fun key => if key ∈ keys then some true else syms key)⟩ := by
  unfold collectFuncs
  rw [collectValues_spec, writesPanic]
  change (⟨funcs.any Option.isNone, some (some fun key => if key ∈
    (((functionWrites funcs).takeWhile Option.isSome).filterMap id).flatten then some true else syms key)⟩ :
    CollectValuesResult) = _
  rw [writesPrefix]

private theorem bracketStops (leading tail : Bytes) (clear : ∀ b ∈ leading, b ≠ 91) :
    (leading ++ 91 :: tail).takeWhile (· != 91) = leading := by
  induction leading with
  | nil => rfl
  | cons first rest ih =>
    have ok := clear first (List.mem_cons_self ..)
    have next : ∀ b ∈ rest, b ≠ 91 := fun b h => clear b (List.mem_cons_of_mem _ h)
    simp [ok, ih next]

/-- Strip one star, then stop receiver qualification at the first
    opening bracket while preserving bytes before it. -/
theorem collectFuncs_pointerGeneric (syms : PackageSymbols) (name leading tail : Bytes)
    (clear : ∀ b ∈ leading, b ≠ 91) :
    let key := leading ++ 46 :: name
    collectFuncs (some (some syms)) [some ⟨name, 42 :: (leading ++ 91 :: tail)⟩] =
      ⟨false, some (some fun value => if value = key then some true else syms value)⟩ := by
  rw [collectFuncs_spec]
  simp [functionKey, trimReceiverStar, bracketStops leading tail clear]

theorem collectFuncs_missingMap (receiver : Option (Option PackageSymbols))
    (funcs : List (Option CollectFuncInput))
    (missing : receiver = none ∨ receiver = some none) :
    collectFuncs receiver funcs = ⟨!funcs.isEmpty, receiver⟩ := by
  cases funcs with
  | nil => rfl
  | cons f rest =>
    rcases missing with rfl | rfl <;> cases f <;> rfl

end GoLean.Go.Doc
