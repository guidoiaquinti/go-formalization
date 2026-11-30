namespace GoLean.Encoding.Json

-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/v2/arshal_time.go#L220-L253
def durationIsNumeric (base : UInt64) : Bool :=
  base != 0 && base != 8601

theorem durationIsNumeric_false_iff (base : UInt64) :
    durationIsNumeric base = false ↔ base = 0 ∨ base = 8601 := by
  by_cases h0 : base = 0 <;> by_cases hISO : base = 8601 <;>
    simp [durationIsNumeric, h0, hISO]

end GoLean.Encoding.Json
