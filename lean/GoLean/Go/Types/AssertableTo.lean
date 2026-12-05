namespace GoLean.Go.Types.AssertableTo

inductive Target where
  | invalid
  | interfaceType
  | concrete (methods : List (Nat × Nat))

/-- Go 1.27.0 src/go/types/api_predicates.go:19–26 and lookup.go:616–624.
For an ordinary source interface, the implementation predicate requires each
method identity and signature to appear in the target method set. IDs encode
package ownership for unexported methods. -/
def assertableTo (required : List (Nat × Nat)) (target : Target) : Bool :=
  match target with
  | .invalid => false
  | .interfaceType => true
  | .concrete methods => required.all (fun m => methods.any (fun offered => offered == m))

theorem assertableTo_invalid (required : List (Nat × Nat)) :
    assertableTo required .invalid = false := rfl

theorem assertableTo_interface (required : List (Nat × Nat)) :
    assertableTo required .interfaceType = true := rfl

theorem assertableTo_single (required offered : Nat × Nat) :
    assertableTo [required] (.concrete [offered]) = (offered == required) := by
  simp [assertableTo]

theorem assertableTo_missing (required : Nat × Nat) (rest : List (Nat × Nat)) :
    assertableTo (required :: rest) (.concrete []) = false := rfl

end GoLean.Go.Types.AssertableTo
