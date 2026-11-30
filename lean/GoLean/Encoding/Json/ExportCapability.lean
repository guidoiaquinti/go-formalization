namespace GoLean.Encoding.Json

/-- Pointer identity is represented by an optional address.
https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/export.go#L36-L43 -/
def exportCapability (allowed : Nat) (provided : Option Nat) : Except String Unit :=
  if provided = some allowed then .ok () else .error "unauthorized call to Export"

theorem exportCapability_acceptsExactly (allowed : Nat) (provided : Option Nat) :
    exportCapability allowed provided = .ok () ↔ provided = some allowed := by
  by_cases h : provided = some allowed <;> simp [exportCapability, h]

end GoLean.Encoding.Json
