namespace GoLean.Encoding.Gob

/-- Go 1.27.0 encoding/gob/encode.go:278–286. Reflect.Kind gives the
numeric kind. The nil observation is used only for the Pointer kind. -/
def gobValid (kind : Nat) (isNil : Bool) : Bool :=
  if kind = 0 then false
  else if kind = 22 then !isNil
  else true

theorem gobValid_iff (kind : Nat) (isNil : Bool) :
    gobValid kind isNil = true ↔ kind ≠ 0 ∧ (kind = 22 → isNil = false) := by
  by_cases invalid : kind = 0 <;> by_cases pointer : kind = 22 <;>
    cases isNil <;> simp_all [gobValid]

end GoLean.Encoding.Gob
