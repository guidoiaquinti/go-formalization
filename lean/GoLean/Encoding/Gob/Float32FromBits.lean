import GoLean.Encoding.Gob.Float64FromBits

namespace GoLean.Encoding.Gob

inductive Float32Check (Error : Type) where
  | value (word : BitVec 64)
  | overflow (error : Error)

/-- Go 1.27.0 encoding/gob/decode.go:321–332. For a finite binary64
    magnitude, the unsigned magnitude word has the same order as its
    value. Nonfinite words lie above the finite range and pass through. -/
def float32FromBits {Error : Type} (word : BitVec 64) (err : Error) : Float32Check Error :=
  let decoded := float64FromBits word
  let magnitude := decoded.toNat % 0x8000000000000000
  if 0x47efffffe0000000 < magnitude ∧ magnitude ≤ 0x7fefffffffffffff then
    .overflow err
  else
    .value decoded

/-- Classify the same check by exponent and fraction, including the
    partial interval at the exponent of the greatest float32 value. -/
theorem float32FromBits_fields {Error : Type} (word : BitVec 64) (err : Error) :
    let decoded := float64FromBits word
    let magnitude := decoded.toNat % 0x8000000000000000
    let exponent := magnitude / 0x10000000000000
    let fraction := magnitude % 0x10000000000000
    float32FromBits word err =
      if exponent < 2047 ∧
          (1150 < exponent ∨ exponent = 1150 ∧ 0xfffffe0000000 < fraction)
      then .overflow err else .value decoded := by
  dsimp only [float32FromBits]
  split <;> split <;> first | rfl | omega

end GoLean.Encoding.Gob
