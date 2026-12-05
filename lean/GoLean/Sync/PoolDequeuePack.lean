import Std.Tactic.BVDecide

namespace GoLean.Sync

/-- Go 1.27.0 src/sync/poolqueue.go:72–76. The method ignores its receiver. -/
def poolDequeuePack (head tail : BitVec 32) : BitVec 64 :=
  (head.zeroExtend 64 <<< 32) ||| (tail &&& 0xffffffff).zeroExtend 64

theorem poolDequeuePack_eq_append (head tail : BitVec 32) :
    poolDequeuePack head tail = head ++ tail := by
  have mask : (0xffffffff : BitVec 32) = BitVec.allOnes 32 := by decide
  apply BitVec.eq_of_getLsbD_eq_iff.mpr
  intro i hi
  simp only [poolDequeuePack, mask, BitVec.and_allOnes, BitVec.getLsbD_or,
    BitVec.getLsbD_shiftLeft, BitVec.zeroExtend, BitVec.getLsbD_setWidth,
    BitVec.getLsbD_append]
  by_cases low : i < 32
  · simp [low, show i < 64 by omega]
  · have high := BitVec.getLsbD_of_ge tail i (by omega)
    simp [low, high, show i < 64 by omega, show i - 32 < 64 by omega]

/-- Go 1.27.0 src/sync/poolqueue.go:65–70. The method ignores its receiver. -/
def poolDequeueUnpack (packed : BitVec 64) : BitVec 32 × BitVec 32 :=
  let mask : BitVec 64 := 0xffffffff
  (((packed >>> 32) &&& mask).truncate 32, (packed &&& mask).truncate 32)

theorem poolDequeueUnpack_reconstruct (packed : BitVec 64) :
    (poolDequeueUnpack packed).1 ++ (poolDequeueUnpack packed).2 = packed := by
  dsimp only [poolDequeueUnpack]
  bv_normalize

end GoLean.Sync
