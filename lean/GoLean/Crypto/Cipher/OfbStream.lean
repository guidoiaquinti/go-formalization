import GoLean.Crypto.Cipher.OfbRefill

namespace GoLean.Crypto.Cipher

private def stream (encrypt : List (BitVec 8) → List (BitVec 8)) (capacity : Nat) :
    Nat → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) → Nat →
    List (BitVec 8) × List (BitVec 8) × List (BitVec 8) × Nat
  | 0, _, out, feedback, used => ([], out, feedback, used)
  | _ + 1, [], out, feedback, used => ([], out, feedback, used)
  | fuel + 1, src, out, feedback, used =>
    let (out, feedback, used) := if out.length - feedback.length ≤ used then
      ofbRefill encrypt capacity used out feedback else (out, feedback, used)
    let written := List.zipWith (· ^^^ ·) src (out.drop used)
    let (tail, out, feedback, used) :=
      stream encrypt capacity fuel (src.drop written.length) out feedback (used + written.length)
    (written ++ tail, out, feedback, used)

/-- Go 1.27.0 crypto/cipher/ofb.go:72–86. The caller supplies a valid
stream state and a length-preserving block callback. The overlap flag
describes inexact overlap after truncating the destination to source length. -/
def ofbXORKeyStream (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (out feedback dst src : List (BitVec 8)) (overlap : Bool) :
    Except String (List (BitVec 8) × List (BitVec 8) × List (BitVec 8) × Nat) :=
  if dst.length < src.length then .error "crypto/cipher: output smaller than input"
  else if overlap then .error "crypto/cipher: invalid buffer overlap"
  else
    let (written, out, feedback, used) := stream encrypt capacity src.length src out feedback used
    .ok (written ++ dst.drop src.length, out, feedback, used)

theorem ofbXORKeyStream_short (encrypt : List (BitVec 8) → List (BitVec 8))
    (capacity used : Nat) (out feedback dst src : List (BitVec 8)) (overlap : Bool)
    (short : dst.length < src.length) :
    ofbXORKeyStream encrypt capacity used out feedback dst src overlap =
      .error "crypto/cipher: output smaller than input" := by
  simp [ofbXORKeyStream, short]

end GoLean.Crypto.Cipher
