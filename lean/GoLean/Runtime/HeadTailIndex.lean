import Init.Data.BitVec.Lemmas

namespace GoLean.Runtime.HeadTailIndex

/-- The queue head occupies the high 32 bits of the runtime/mspanset.go word. -/
def makeHeadTailIndex (head tail : BitVec 32) : BitVec 64 :=
  (head.setWidth 64 <<< 32) ||| tail.setWidth 64

def head (word : BitVec 64) : BitVec 32 := (word >>> 32).setWidth 32
def tail (word : BitVec 64) : BitVec 32 := word.setWidth 32
def split (word : BitVec 64) : BitVec 32 × BitVec 32 := (head word, tail word)

theorem pack_append (h t : BitVec 32) : makeHeadTailIndex h t = h ++ t := by
  simpa only [makeHeadTailIndex, BitVec.setWidth_eq] using
    (BitVec.setWidth_append_eq_shiftLeft_setWidth_or (b := h) (b' := t) (w'' := 64)).symm

theorem head_pack (h t : BitVec 32) : head (makeHeadTailIndex h t) = h := by
  rw [pack_append]
  exact BitVec.setWidth_ushiftRight_eq_extractLsb.trans BitVec.extractLsb'_append_eq_left

theorem tail_pack (h t : BitVec 32) : tail (makeHeadTailIndex h t) = t := by
  rw [pack_append]
  exact BitVec.setWidth_append_eq_right

theorem split_pack (h t : BitVec 32) : split (makeHeadTailIndex h t) = (h, t) := by
  simp only [split, head_pack, tail_pack]

/-- Sequential observations of individual atomic operations on the packed word. -/
def load (word : BitVec 64) := word

def cas (word old new : BitVec 64) : Bool × BitVec 64 :=
  if word == old then (true, new) else (false, word)

def incHead (word : BitVec 64) := word + ((1 : BitVec 64) <<< (32 : Nat))
def decHead (word : BitVec 64) := word + (-((1 : BitVec 64) <<< (32 : Nat)))
def reset (_ : BitVec 64) : BitVec 64 := 0

theorem load_word (word : BitVec 64) : load word = word := rfl
theorem cas_match (word new : BitVec 64) : cas word word new = (true, new) := by simp [cas]
theorem cas_miss (word old new : BitVec 64) (h : word ≠ old) :
    cas word old new = (false, word) := by simp [cas, h]

theorem incHead_tail (word : BitVec 64) : tail (incHead word) = tail word := by
  unfold tail incHead
  rw [BitVec.setWidth_add _ _ (by decide), BitVec.setWidth_shiftLeft_of_le (by decide),
    BitVec.shiftLeft_eq_zero (by decide), BitVec.add_zero]

theorem decHead_tail (word : BitVec 64) : tail (decHead word) = tail word := by
  unfold tail decHead
  rw [← BitVec.shiftLeft_neg, BitVec.setWidth_add _ _ (by decide),
    BitVec.setWidth_shiftLeft_of_le (by decide), BitVec.shiftLeft_eq_zero (by decide), BitVec.add_zero]

theorem reset_word (word : BitVec 64) : reset word = 0 := rfl

end GoLean.Runtime.HeadTailIndex
