import Init.Data.BitVec.Lemmas

namespace GoLean.Crypto.Des

/-- Go 1.27.0 crypto/des/block.go:240–249. Reorders six-bit groups
into byte lanes, keeping the full eight-bit extraction in each lane. -/
def unpack (x : BitVec 64) : BitVec 64 :=
  ((x >>> 6) &&& 0xff) |||
  (((x >>> 18) &&& 0xff) <<< 8) |||
  (((x >>> 30) &&& 0xff) <<< 16) |||
  (((x >>> 42) &&& 0xff) <<< 24) |||
  ((x &&& 0xff) <<< 32) |||
  (((x >>> 12) &&& 0xff) <<< 40) |||
  (((x >>> 24) &&& 0xff) <<< 48) |||
  (((x >>> 36) &&& 0xff) <<< 56)

theorem unpack_ignores_high_bits (x : BitVec 64) :
    unpack x = unpack (x &&& 0x3ffffffffffff) := by
  simp only [unpack, BitVec.ushiftRight_and_distrib, BitVec.and_assoc]
  rfl

theorem unpack_last_group :
    unpack (0x3000000000000 : BitVec 64) = 0xc0000000 := by decide

end GoLean.Crypto.Des
