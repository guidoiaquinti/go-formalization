import GoLean.Math.Bits.Reversal

namespace GoLean.Encoding.Gob

/-- Go 1.27.0, encode.go:210–213. The input is the word read by
    math.Float64bits, preserving every binary64 encoding. -/
def floatBits (word : BitVec 64) : BitVec 64 :=
  GoLean.Math.Bits.reverseBytes64 word

theorem floatBits_bytePositions (word : BitVec 64) :
    GoLean.Math.Bits.IsByteReverse word (floatBits word) :=
  GoLean.Math.Bits.reverseBytes64_spec word

end GoLean.Encoding.Gob
