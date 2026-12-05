namespace GoLean.Go.Types.AssignableTo

inductive Shape where
  | scalar (kind : Nat)
  | nilable
  | channel (direction element : Nat)
  | interfaceType (methods : List Nat)

structure View where
  valid : Bool
  identity : Nat
  underlying : Nat
  named : Bool
  untyped : Nat
  shape : Shape
  methods : List Nat

private def untypedAssignable (kind : Nat) (target : Shape) : Bool :=
  match target with
  | .interfaceType methods => kind == 4 || methods.isEmpty
  | .nilable | .channel _ _ => kind == 4
  | .scalar category => kind == category

/-- Go 1.27.0 src/go/types/api_predicates.go:33–37 and operand.go:328–415.
Views contain canonical identities after alias resolution. The destination is
typed, and method lists describe ordinary interfaces and resolved method sets.
Untyped source categories encode bool, numeric, string and nil. -/
def assignableTo (source target : View) : Bool :=
  if !target.valid then true
  else if source.identity == target.identity then true
  else if source.untyped != 0 then untypedAssignable source.untyped target.shape
  else if source.underlying == target.underlying && !(source.named && target.named) then true
  else match source.shape, target.shape with
  | _, .interfaceType required => !source.valid || required.all (fun m => source.methods.contains m)
  | .channel 0 elem, .channel _ other => elem == other && !(source.named && target.named)
  | _, _ => false

theorem assignableTo_self (value : View) :
    assignableTo value value = true := by
  by_cases valid : value.valid <;> simp [assignableTo, valid]

theorem assignableTo_identicalUnderlying (source target : View)
    (typed : source.untyped = 0)
    (same : source.underlying = target.underlying)
    (unnamed : source.named = false ∨ target.named = false) :
    assignableTo source target = true := by
  by_cases valid : !target.valid
  · simp [assignableTo, valid]
  by_cases identical : source.identity = target.identity
  · simp [assignableTo, valid, identical]
  · simp [assignableTo, valid, identical, typed, same, unnamed]

end GoLean.Go.Types.AssignableTo
