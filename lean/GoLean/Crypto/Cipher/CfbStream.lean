import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

private def cfbBlocks (encrypt : List (BitVec 8) → List (BitVec 8)) (decrypt : Bool) :
    Nat → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) → Nat →
    List (BitVec 8) × List (BitVec 8) × List (BitVec 8) × Nat
  | 0, _, out, next, used => ([], out, next, used)
  | _ + 1, [], out, next, used => ([], out, next, used)
  | fuel + 1, src, out, next, used =>
    let (out, used) := if used == out.length then (encrypt next, 0) else (out, used)
    let written := List.zipWith (· ^^^ ·) src (out.drop used)
    let count := written.length
    let feedback := if decrypt then src.take count else written
    let next := next.take used ++ feedback ++ next.drop (used + count)
    let (tail, out, next, used) :=
      cfbBlocks encrypt decrypt fuel (src.drop count) out next (used + count)
    (written ++ tail, out, next, used)

/-- Go 1.27.0 crypto/cipher/cfb.go:24–52. Models valid block state
and a pure, length-preserving block encryption callback. On decryption
the source bytes are captured before an exact in-place XOR. -/
def cfbXORKeyStream (encrypt : List (BitVec 8) → List (BitVec 8))
    (decrypt overlap : Bool) (used : Nat) (out next dst src : List (BitVec 8)) :
    Except String (List (BitVec 8) × List (BitVec 8) × List (BitVec 8) × Nat) :=
  if dst.length < src.length then .error "crypto/cipher: output smaller than input"
  else if overlap then .error "crypto/cipher: invalid buffer overlap"
  else
    let (written, out, next, used) := cfbBlocks encrypt decrypt src.length src out next used
    .ok (written ++ dst.drop src.length, out, next, used)

theorem cfbXORKeyStream_short (encrypt : List (BitVec 8) → List (BitVec 8))
    (decrypt overlap : Bool) (used : Nat) (out next dst src : List (BitVec 8))
    (short : dst.length < src.length) :
    cfbXORKeyStream encrypt decrypt overlap used out next dst src =
      .error "crypto/cipher: output smaller than input" := by
  simp [cfbXORKeyStream, short]

end GoLean.Crypto.Cipher
