namespace GoLean.Reflect.TypeFields

inductive Receiver where
  | nonstruct (descriptor : String)
  | struct (fields : List Nat)

private def visit : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | budget + 1, field :: rest => field :: visit budget rest

/-- Go 1.27.0, src/reflect/type.go:944–955. The constructor checks
the kind; the returned iterator visits indexed field identities
from zero on each invocation, with no retained traversal cursor. -/
def typeFields (t : Receiver) (first second : Nat) : Except String (List Nat × List Nat) :=
  match t with
  | .nonstruct descriptor => .error ("reflect: Fields of non-struct type " ++ descriptor)
  | .struct fields => .ok (visit (first + 1) fields, visit (second + 1) fields)

private theorem visit_prefix (budget : Nat) (fields : List Nat) :
    visit budget fields = fields.take budget := by
  induction budget generalizing fields with
  | zero => rfl
  | succ budget ih => cases fields <;> simp [visit, ih]

theorem typeFields_restart (fields : List Nat) (first second : Nat) :
    typeFields (.struct fields) first second =
      .ok (fields.take (first + 1), fields.take (second + 1)) := by
  simp [typeFields, visit_prefix]

theorem typeFields_nonstruct (descriptor : String) (first second : Nat) :
    typeFields (.nonstruct descriptor) first second =
      .error ("reflect: Fields of non-struct type " ++ descriptor) := rfl

end GoLean.Reflect.TypeFields
