import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

private def encryptBlocks (encrypt : List (BitVec 8) → List (BitVec 8)) (width : Nat) :
    Nat → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) × List (BitVec 8)
  | 0, _, iv => ([], iv)
  | n + 1, src, iv =>
    let block := encrypt (List.zipWith (· ^^^ ·) (src.take width) iv)
    let (tail, final) := encryptBlocks encrypt width n (src.drop width) block
    (block ++ tail, final)

/-- Go 1.27.0 crypto/cipher/cbc.go:79–107. The IV determines the
positive block size. The callback encrypts a whole block in place. -/
def cbcEncryptBlocks (encrypt : List (BitVec 8) → List (BitVec 8))
    (iv dst src : List (BitVec 8)) (overlap isAES : Bool) :
    Except String (List (BitVec 8) × List (BitVec 8)) :=
  if src.length % iv.length ≠ 0 then .error "crypto/cipher: input not full blocks"
  else if dst.length < src.length then .error "crypto/cipher: output smaller than input"
  else if overlap then .error "crypto/cipher: invalid buffer overlap"
  else if isAES then .error "crypto/cipher: internal error: generic CBC used with AES"
  else
    let (written, final) := encryptBlocks encrypt iv.length (src.length / iv.length) src iv
    .ok (written ++ dst.drop src.length, final)

theorem cbcEncryptBlocks_partial (encrypt : List (BitVec 8) → List (BitVec 8))
    (iv dst src : List (BitVec 8)) (overlap isAES : Bool)
    (partialBlock : src.length % iv.length ≠ 0) :
    cbcEncryptBlocks encrypt iv dst src overlap isAES =
      .error "crypto/cipher: input not full blocks" := by
  simp [cbcEncryptBlocks, partialBlock]

theorem cbcEncryptBlocks_empty (encrypt : List (BitVec 8) → List (BitVec 8))
    (iv dst : List (BitVec 8)) :
    cbcEncryptBlocks encrypt iv dst [] false false = .ok (dst, iv) := by
  simp [cbcEncryptBlocks, encryptBlocks]

end GoLean.Crypto.Cipher
