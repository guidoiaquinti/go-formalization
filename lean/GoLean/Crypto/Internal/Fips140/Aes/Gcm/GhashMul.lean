import Init.Data.BitVec.Lemmas

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def masked (word : BitVec 32) (lane : Nat) : BitVec 64 :=
  (word &&& (0x11111111 <<< lane)).zeroExtend 64

private def productLane (x y : BitVec 32) (lane : Nat) : BitVec 64 :=
  ((masked x 0 * masked y lane) ^^^
    (masked x 1 * masked y ((lane + 3) % 4)) ^^^
    (masked x 2 * masked y ((lane + 2) % 4)) ^^^
    (masked x 3 * masked y ((lane + 1) % 4))) &&& (0x1111111111111111 <<< lane)

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/ghash.go:24–71.
Models the four masked lanes and their circulant multiplication. -/
def ghashMul (x y : BitVec 32) : BitVec 64 :=
  productLane x y 0 ||| productLane x y 1 ||| productLane x y 2 ||| productLane x y 3

theorem ghashMul_zero (word : BitVec 32) :
    ghashMul 0 word = 0 ∧ ghashMul word 0 = 0 := by
  simp [ghashMul, productLane, masked]

theorem ghashMul_highBit :
    ghashMul 0x80000000 0x80000000 = 0x4000000000000000 := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
