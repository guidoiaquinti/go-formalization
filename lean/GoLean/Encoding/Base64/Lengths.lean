namespace GoLean.Encoding.Base64

def noPadding : BitVec 32 := BitVec.ofInt 32 (-1)

/-- Go 1.27.0 encoding/base64/base64.go:285–290. The intermediate in
the padded path wraps at Go int width before division. -/
def encodedLen (n : BitVec w) (pad : BitVec 32) : BitVec w :=
  if pad == noPadding then
    BitVec.ofInt w (n.toInt.tdiv 3 * 4 + (n.toInt.tmod 3 * 8 + 5).tdiv 6)
  else
    let rounded := n + 2
    BitVec.ofInt w (rounded.toInt.tdiv 3 * 4)

/-- Go 1.27.0 encoding/base64/base64.go:653–660. -/
def decodedLen (n : BitVec w) (pad : BitVec 32) : BitVec w :=
  let full := n.toInt.tdiv 4 * 3
  if pad == noPadding then
    BitVec.ofInt w (full + (n.toInt.tmod 4 * 6).tdiv 8)
  else BitVec.ofInt w full

/-- Go 1.27.0 encoding/base64/base64.go:649–651. -/
def encodingDecodedLen (n : BitVec w) (pad : BitVec 32) : BitVec w :=
  decodedLen n pad

theorem encodedLen_single (pad : BitVec 32) :
    encodedLen (1 : BitVec 32) pad = if pad == noPadding then 2 else 4 := by
  unfold encodedLen
  split <;> rfl

theorem decodedLen_partial (pad : BitVec 32) :
    decodedLen (3 : BitVec 32) pad = if pad == noPadding then 2 else 0 := by
  unfold decodedLen
  split <;> rfl

theorem encodingDecodedLen_partial (pad : BitVec 32) :
    encodingDecodedLen (3 : BitVec 64) pad = if pad == noPadding then 2 else 0 := by
  unfold encodingDecodedLen decodedLen
  split <;> rfl

end GoLean.Encoding.Base64
