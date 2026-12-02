import Init.Data.BitVec.Lemmas

namespace GoLean.Crypto.Des

private def mixed (box : Nat → Nat → BitVec 32) (right : BitVec 32) (key : BitVec 64) :
    BitVec 32 :=
  let high := right ^^^ (key >>> 32).setWidth 32
  let low := ((right <<< 28) ||| (right >>> 4)) ^^^ key.setWidth 32
  let lane (word : BitVec 32) (shift : Nat) := ((word >>> shift) &&& 0x3f).toNat
  box 7 (lane high 0) ^^^ box 5 (lane high 8) ^^^
    box 3 (lane high 16) ^^^ box 1 (lane high 24) ^^^
    box 6 (lane low 0) ^^^ box 4 (lane low 8) ^^^
    box 2 (lane low 16) ^^^ box 0 (lane low 24)

/-- Go 1.27.0 crypto/des/block.go:40–68. The caller provides the
already initialized lookup table. The second round uses the modified left half. -/
def feistel (box : Nat → Nat → BitVec 32) (left right : BitVec 32)
    (key0 key1 : BitVec 64) : BitVec 32 × BitVec 32 :=
  let nextLeft := left ^^^ mixed box right key0
  (nextLeft, right ^^^ mixed box nextLeft key1)

theorem feistel_zero_table (left right : BitVec 32) (key0 key1 : BitVec 64) :
    feistel (fun _ _ => 0) left right key0 key1 = (left, right) := by
  simp [feistel, mixed]

theorem feistel_second_round_uses_updated_left :
    feistel (fun box index => if box = 7 then BitVec.ofNat 32 (index + 1) else 0)
      0 1 0 0 = (2, 2) := by decide

end GoLean.Crypto.Des
