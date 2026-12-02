import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

/-- Go 1.27.0 crypto/cipher/cbc.go:110–115. The boolean denotes the
length panic and the returned bytes describe the receiver's IV storage.
The input is read as a snapshot, including when slices overlap. -/
def cbcEncrypterSetIV (current input : List (BitVec 8)) : Bool × List (BitVec 8) :=
  if input.length = current.length then (false, input) else (true, current)

theorem cbcEncrypterSetIV_copies (current input : List (BitVec 8))
    (fits : input.length = current.length) :
    cbcEncrypterSetIV current input = (false, input) := by
  simp [cbcEncrypterSetIV, fits]

theorem cbcEncrypterSetIV_rejects (current input : List (BitVec 8))
    (mismatch : input.length ≠ current.length) :
    cbcEncrypterSetIV current input = (true, current) := by
  simp [cbcEncrypterSetIV, mismatch]

/-- Go 1.27.0 crypto/cipher/cbc.go:202–207 makes the same length check
and in-place copy on a decrypter receiver. -/
def cbcDecrypterSetIV := cbcEncrypterSetIV

theorem cbcDecrypterSetIV_copies (current input : List (BitVec 8))
    (fits : input.length = current.length) :
    cbcDecrypterSetIV current input = (false, input) :=
  cbcEncrypterSetIV_copies current input fits

theorem cbcDecrypterSetIV_rejects (current input : List (BitVec 8))
    (mismatch : input.length ≠ current.length) :
    cbcDecrypterSetIV current input = (true, current) :=
  cbcEncrypterSetIV_rejects current input mismatch

end GoLean.Crypto.Cipher
