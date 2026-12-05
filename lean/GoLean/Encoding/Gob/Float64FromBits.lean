import GoLean.Encoding.Gob.FloatBits

namespace GoLean.Encoding.Gob

/-- Go 1.27.0 encoding/gob/decode.go:312–315. The result is projected
    to the exact binary64 word consumed by math.Float64frombits. -/
def float64FromBits (word : BitVec 64) : BitVec 64 :=
  GoLean.Math.Bits.reverseBytes64 word

theorem float64FromBits_bytePositions (word : BitVec 64) :
    GoLean.Math.Bits.IsByteReverse word (float64FromBits word) :=
  GoLean.Math.Bits.reverseBytes64_spec word

theorem float64FromBits_roundTrip (word : BitVec 64) :
    float64FromBits (floatBits word) = word := by
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  let j := (7 - i / 8) * 8 + i % 8
  have jBound : j < 64 := by dsimp [j]; omega
  have back : (7 - j / 8) * 8 + j % 8 = i := by
    have byte : j / 8 = 7 - i / 8 := by dsimp [j]; omega
    have offset : j % 8 = i % 8 := by dsimp [j]; omega
    rw [byte, offset]
    omega
  change (float64FromBits (floatBits word)).getLsbD i = word.getLsbD i
  rw [show (float64FromBits (floatBits word)).getLsbD i = (floatBits word).getLsbD j
    from float64FromBits_bytePositions (floatBits word) i hi]
  rw [show (floatBits word).getLsbD j = word.getLsbD ((7 - j / 8) * 8 + j % 8)
    from floatBits_bytePositions word j jBound, back]

end GoLean.Encoding.Gob
