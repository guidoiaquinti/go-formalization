import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

private def decryptBackwards (decrypt : List (BitVec 8) → List (BitVec 8))
    (width : Nat) (iv : List (BitVec 8)) :
    Nat → List (BitVec 8) → List (BitVec 8)
  | 0, _ => []
  | n + 1, src =>
    let start := n * width
    let previous := if n == 0 then iv else (src.drop (start - width)).take width
    let block := List.zipWith (· ^^^ ·) (decrypt ((src.drop start).take width)) previous
    decryptBackwards decrypt width iv n src ++ block

/-- Go 1.27.0 crypto/cipher/cbc.go:158–197. For valid block state
the captured final ciphertext becomes the IV, and the old IV becomes scratch. -/
def cbcDecryptBlocks (decrypt : List (BitVec 8) → List (BitVec 8))
    (iv scratch dst src : List (BitVec 8)) (overlap isAES : Bool) :
    Except String (List (BitVec 8) × List (BitVec 8) × List (BitVec 8)) :=
  if src.length % iv.length ≠ 0 then .error "crypto/cipher: input not full blocks"
  else if dst.length < src.length then .error "crypto/cipher: output smaller than input"
  else if overlap then .error "crypto/cipher: invalid buffer overlap"
  else if isAES then .error "crypto/cipher: internal error: generic CBC used with AES"
  else if src.isEmpty then .ok (dst, iv, scratch)
  else
    let last := src.drop (src.length - iv.length)
    let written := decryptBackwards decrypt iv.length iv (src.length / iv.length) src
    .ok (written ++ dst.drop src.length, last, iv)

theorem cbcDecryptBlocks_empty (decrypt : List (BitVec 8) → List (BitVec 8))
    (iv scratch dst : List (BitVec 8)) :
    cbcDecryptBlocks decrypt iv scratch dst [] false false = .ok (dst, iv, scratch) := by
  simp [cbcDecryptBlocks]

end GoLean.Crypto.Cipher
