import GoLean.Reflect.EnumString

namespace GoLean.Reflect

/-- Go 1.27.0, src/reflect/value.go:179–184. An invalid kind uses
the zero-Value spelling, while other kinds delegate to Kind.String. -/
def valueErrorError {width : Nat} (method : String) (kind : BitVec width) : String :=
  let messageStart := "reflect: call of " ++ method ++ " on "
  if kind = 0 then messageStart ++ "zero Value"
  else messageStart ++ kindString kind ++ " Value"

theorem valueErrorError_zero (method : String) (width : Nat) :
    valueErrorError method (0 : BitVec width) = "reflect: call of " ++ method ++ " on " ++ "zero Value" := by
  simp [valueErrorError]

theorem valueErrorError_nonzero {width : Nat} (method : String) (kind : BitVec width)
    (nonzero : kind ≠ 0) :
    valueErrorError method kind = "reflect: call of " ++ method ++ " on " ++ kindString kind ++ " Value" := by
  simp only [valueErrorError, ite_eq_right nonzero]

theorem valueErrorError_unknown32 (method : String) :
    valueErrorError method (BitVec.ofNat 32 0xffffffff) =
    "reflect: call of " ++ method ++ " on " ++ "kind-1" ++ " Value" := by
  rw [valueErrorError_nonzero _ _ (by decide)]
  rw [kindString_wordMax.1]

theorem valueErrorError_unknown64 (method : String) :
    valueErrorError method (BitVec.ofNat 64 0xffffffffffffffff) =
    "reflect: call of " ++ method ++ " on " ++ "kind-1" ++ " Value" := by
  rw [valueErrorError_nonzero _ _ (by decide)]
  rw [kindString_wordMax.2]

end GoLean.Reflect
