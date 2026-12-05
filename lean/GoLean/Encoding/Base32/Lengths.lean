namespace GoLean.Encoding.Base32

def noPadding : BitVec 32 := BitVec.ofInt 32 (-1)

/-- Go 1.27.0 encoding/base32/base32.go:282–287. The padded
numerator wraps at Go int width before division. -/
def encodedLen (n : BitVec w) (pad : BitVec 32) : BitVec w :=
  if pad == noPadding then
    BitVec.ofInt w (n.toInt.tdiv 5 * 8 + (n.toInt.tmod 5 * 8 + 4).tdiv 5)
  else BitVec.ofInt w ((n + 4).toInt.tdiv 5 * 8)

/-- Go 1.27.0 encoding/base32/base32.go:580–585. -/
def decodedLen (n : BitVec w) (pad : BitVec 32) : BitVec w :=
  let full := n.toInt.tdiv 8 * 5
  if pad == noPadding then BitVec.ofInt w (full + (n.toInt.tmod 8 * 5).tdiv 8)
  else BitVec.ofInt w full

/-- Go 1.27.0 encoding/base32/base32.go:576–578. -/
def encodingDecodedLen (n : BitVec w) (pad : BitVec 32) : BitVec w :=
  decodedLen n pad

theorem encodedLen_single (pad : BitVec 32) :
    encodedLen (1 : BitVec 32) pad = if pad == noPadding then 2 else 8 := by
  unfold encodedLen
  split <;> rfl

theorem decodedLen_partial (pad : BitVec 32) :
    decodedLen (7 : BitVec 32) pad = if pad == noPadding then 4 else 0 := by
  unfold decodedLen
  split <;> rfl

theorem encodingDecodedLen_partial (pad : BitVec 32) :
    encodingDecodedLen (7 : BitVec 64) pad = if pad == noPadding then 4 else 0 := by
  unfold encodingDecodedLen decodedLen
  split <;> rfl

end GoLean.Encoding.Base32
