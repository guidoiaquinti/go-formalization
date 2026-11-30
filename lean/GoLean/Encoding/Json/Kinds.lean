namespace GoLean.Encoding.Json.Kinds

/-- Go's pinned reflect.Kind discriminants from Bool through Uintptr are consecutive. -/
def mapKeyWithUniqueRepresentation (kind : Nat) (allowInvalidUTF8 : Bool) : Bool :=
  if 1 ≤ kind && kind ≤ 12 then true
  else kind == 24 && !allowInvalidUTF8

def stringOrNumberKind (isString : Bool) : Nat :=
  if isString then 34 else 48

theorem uniqueStringKey (flag : Bool) : mapKeyWithUniqueRepresentation 24 flag = !flag := rfl
theorem stringOrNumberKind_distinct :
    stringOrNumberKind true = 34 ∧ stringOrNumberKind false = 48 := ⟨rfl, rfl⟩

end GoLean.Encoding.Json.Kinds
