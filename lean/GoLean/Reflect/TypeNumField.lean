namespace GoLean.Reflect.TypeNumField

inductive Field where
  | ordinary
  | embedded (directChildren : Nat)

inductive Descriptor where
  | struct (fields : List Field)
  | other (name : String)

/-- Go 1.27.0, src/reflect/type.go:812–818. NumField counts
direct metadata entries without examining an embedded type's fields. -/
def typeNumField : Descriptor → Except String Nat
  | .struct fields => .ok fields.length
  | .other name => .error ("reflect: NumField of non-struct type " ++ name)

theorem typeNumField_direct (fields : List Field) :
    typeNumField (.struct fields) = .ok fields.length := rfl

theorem typeNumField_append (before after : List Field) :
    typeNumField (.struct (before ++ after)) = .ok (before.length + after.length) := by
  simp [typeNumField]

theorem typeNumField_embed (fields : List Field) (children : Nat) :
    typeNumField (.struct (.embedded children :: fields)) = .ok (fields.length + 1) := rfl

theorem typeNumField_nonstruct (name : String) :
    typeNumField (.other name) = .error ("reflect: NumField of non-struct type " ++ name) := rfl

end GoLean.Reflect.TypeNumField
