import GoLean.Crypto.Cipher.CtrRefill

namespace GoLean.Crypto.Cipher

private def stream (encrypt : List (BitVec 8) → List (BitVec 8)) (capacity : Nat) :
    Nat → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) → Nat →
    List (BitVec 8) × List (BitVec 8) × List (BitVec 8) × Nat
  | 0, _, out, feedback, used => ([], out, feedback, used)
  | _ + 1, [], out, feedback, used => ([], out, feedback, used)
  | fuel + 1, src, out, feedback, used =>
    let (out, feedback, used) := if out.length - feedback.length ≤ used then
      ctrRefill encrypt capacity used out feedback else (out, feedback, used)
    let written := List.zipWith (· ^^^ ·) src (out.drop used)
    let (tail, out, feedback, used) :=
      stream encrypt capacity fuel (src.drop written.length) out feedback (used + written.length)
    (written ++ tail, out, feedback, used)

/-- Go 1.27.0 crypto/cipher/ctr.go:96–115. The caller supplies a valid
stream state and a length-preserving block callback. The overlap flag
describes inexact overlap after truncating the destination to source length. -/
def ctrXORKeyStream (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (out feedback dst src : List (BitVec 8)) (overlap isAES : Bool) :
    Except String (List (BitVec 8) × List (BitVec 8) × List (BitVec 8) × Nat) :=
  if dst.length < src.length then .error "crypto/cipher: output smaller than input"
  else if overlap then .error "crypto/cipher: invalid buffer overlap"
  else if isAES then .error "crypto/cipher: internal error: generic CTR used with AES"
  else
    let (written, out, feedback, used) := stream encrypt capacity src.length src out feedback used
    .ok (written ++ dst.drop src.length, out, feedback, used)

theorem ctrXORKeyStream_short (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (out feedback dst src : List (BitVec 8)) (overlap isAES : Bool)
    (short : dst.length < src.length) :
    ctrXORKeyStream encrypt capacity used out feedback dst src overlap isAES =
      .error "crypto/cipher: output smaller than input" := by
  simp [ctrXORKeyStream, short]

end GoLean.Crypto.Cipher
