import GoLean.Encoding.Json.LegacyOptions

namespace GoLean.Encoding.Json

/-- Go 1.27.0 encoding/json/v2_encode.go:185–187. The v2 encoder is a
callback and receives the legacy option words. -/
def marshal (marshalV2 : α → (Nat × Nat) → Except ε (List Nat)) (value : α) :
    Except ε (List Nat) :=
  marshalV2 value defaultOptionsV1

theorem marshal_legacy (marshalV2 : α → (Nat × Nat) → Except ε (List Nat)) (value : α) :
    marshal marshalV2 value = marshalV2 value defaultOptionsV1 := rfl

end GoLean.Encoding.Json
