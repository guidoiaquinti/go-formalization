import GoLean.Encoding.Json.LegacyOptions

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_decode.go:110–112. The delegated decoder
returns the final destination even when it reports an error. -/
def unmarshal (unmarshalV2 : List Nat → α → (Nat × Nat) → α × Except ε Unit)
    (bytes : List Nat) (destination : α) : α × Except ε Unit :=
  unmarshalV2 bytes destination defaultOptionsV1

theorem unmarshal_legacy
    (unmarshalV2 : List Nat → α → (Nat × Nat) → α × Except ε Unit)
    (bytes : List Nat) (destination : α) :
    unmarshal unmarshalV2 bytes destination =
      unmarshalV2 bytes destination defaultOptionsV1 := rfl

end GoLean.Encoding.Json
