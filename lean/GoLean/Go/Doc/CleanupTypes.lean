namespace GoLean.Go.Doc

abbrev CleanupFunctions := Nat → Option Nat

structure CleanupType where
  key : Nat
  visible : Bool
  predeclared : Bool
  declared : Bool
  embedded : Bool
  values : List Nat
  factories : CleanupFunctions
  methods : CleanupFunctions

structure CleanupState where
  values : List Nat
  functions : CleanupFunctions
  types : Nat → Bool

private def rescues (dotImport : Bool) (entry : CleanupType) : Bool :=
  !entry.declared && (entry.predeclared || entry.visible && (entry.embedded || dotImport))

private def cleanupStep (dotImport : Bool) (state : CleanupState)
    (entry : CleanupType) : CleanupState :=
  let rescued := rescues dotImport entry
  let withFactories := fun key => (entry.factories key).or (state.functions key)
  let withMethods := fun key =>
    (withFactories key).or (if entry.predeclared then none else entry.methods key)
  let deletes := !entry.declared || !entry.visible
  ⟨if rescued then state.values ++ entry.values else state.values,
    if rescued then withMethods else state.functions,
    fun key => state.types key && !(deletes && key == entry.key)⟩

/-- Go 1.27.0, src/go/doc/reader.go:781–815. The caller supplies one
    enumeration of the type map, including the Go visibility and
    predeclared-type classification of each name. Function maps denote
    optional bindings, so a present entry can carry the projected nil tag. -/
def cleanupTypes (dotImport : Bool) (state : CleanupState)
    (entries : List CleanupType) : CleanupState :=
  entries.foldl (cleanupStep dotImport) state

theorem cleanupTypes_values (dotImport : Bool) (state : CleanupState)
    (entries : List CleanupType) :
    (cleanupTypes dotImport state entries).values =
      state.values ++ (entries.filter (rescues dotImport)).flatMap CleanupType.values := by
  induction entries generalizing state with
  | nil => simp [cleanupTypes]
  | cons entry rest ih =>
    rw [cleanupTypes, List.foldl_cons, ← cleanupTypes, ih]
    cases h : rescues dotImport entry <;>
      simp [cleanupStep, h, List.append_assoc]

theorem cleanupTypes_survivors (dotImport : Bool) (state : CleanupState)
    (entries : List CleanupType) (key : Nat) :
    (cleanupTypes dotImport state entries).types key =
      (state.types key && !(entries.any fun entry =>
        (!entry.declared || !entry.visible) && key == entry.key)) := by
  induction entries generalizing state with
  | nil => simp [cleanupTypes]
  | cons entry rest ih =>
    rw [cleanupTypes, List.foldl_cons, ← cleanupTypes, ih]
    simp [cleanupStep, Bool.not_or, Bool.and_assoc]

/-- At each visit factories overwrite existing bindings. A method fills
    only a missing binding, and predeclared types never supply methods. -/
theorem cleanupTypes_function (dotImport : Bool) (state : CleanupState)
    (entry : CleanupType) (key : Nat) :
    (cleanupTypes dotImport state [entry]).functions key =
      if rescues dotImport entry then
        match entry.factories key, state.functions key with
        | some factory, _ => some factory
        | none, some previous => some previous
        | none, none => if entry.predeclared then none else entry.methods key
      else state.functions key := by
  cases h : rescues dotImport entry <;>
    cases f : entry.factories key <;> cases old : state.functions key <;>
    simp [cleanupTypes, cleanupStep, h, f, old, Option.or]

private def resolveBinding (dotImport : Bool) (key : Nat) (previous : Option Nat)
    (entry : CleanupType) : Option Nat :=
  if rescues dotImport entry then
    match entry.factories key, previous with
    | some factory, _ => some factory
    | none, some found => some found
    | none, none => if entry.predeclared then none else entry.methods key
  else previous

theorem cleanupTypes_bindings (dotImport : Bool) (state : CleanupState)
    (entries : List CleanupType) (key : Nat) :
    (cleanupTypes dotImport state entries).functions key =
      entries.foldl (resolveBinding dotImport key) (state.functions key) := by
  induction entries generalizing state with
  | nil => rfl
  | cons entry rest ih =>
    rw [cleanupTypes, List.foldl_cons, ← cleanupTypes, ih, List.foldl_cons]
    have binding := cleanupTypes_function dotImport state entry key
    change (cleanupStep dotImport state entry).functions key =
      resolveBinding dotImport key (state.functions key) entry at binding
    rw [binding]

end GoLean.Go.Doc
