namespace GoLean.Reflect.PanicNotBool

structure ValueError where
  method : String
  kind : Nat
  deriving DecidableEq

/-- Go 1.27.0, src/reflect/value.go:187–205, 218–223, 289–291.
The helper delegates to the kind guard. The caller option represents the
exported reflect.Value method selected by the runtime frame lookup. -/
def panicNotBool (kind : Nat) (caller : Option String) : Except ValueError Unit :=
  if kind == 1 then .ok ()
  else .error ⟨caller.getD "unknown method", kind⟩

theorem panicNotBool_bool (caller : Option String) :
    panicNotBool 1 caller = .ok () := rfl

theorem panicNotBool_named (kind : Nat) (method : String) (notBool : kind ≠ 1) :
    panicNotBool kind (some method) = .error ⟨method, kind⟩ := by
  simp [panicNotBool, notBool]

theorem panicNotBool_unknown (kind : Nat) (notBool : kind ≠ 1) :
    panicNotBool kind none = .error ⟨"unknown method", kind⟩ := by
  simp [panicNotBool, notBool]

end GoLean.Reflect.PanicNotBool
