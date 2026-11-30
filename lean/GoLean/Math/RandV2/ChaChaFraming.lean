import GoLean.Bytes.Affix

namespace GoLean.Math.RandV2

open GoLean.Bytes (Slice)

/-- The raw-byte comparison and returned slice descriptor in chacha8.go. -/
def cutPrefix (input : Slice) (pre : List (BitVec 8)) : Slice × Bool :=
  GoLean.Bytes.cutPrefix input pre

theorem cutPrefix_spec (input : Slice) (pre : List (BitVec 8)) :
    (cutPrefix input pre).2 = GoLean.Bytes.hasPrefix input pre ∧
    ((cutPrefix input pre).2 = true →
       (cutPrefix input pre).1 =
        input.map (fun (bytes, cap) => (bytes.drop pre.length, cap - pre.length))) ∧
    ((cutPrefix input pre).2 = false → (cutPrefix input pre).1 = input) :=
  GoLean.Bytes.cutPrefix_spec input pre

/-- None is normal rejection. An error represents a slice-bounds panic. -/
def readUint8LengthPrefixed (input : Slice) : Except Unit (Option (Slice × Slice)) :=
  match input with
  | some (head :: tail, cap) =>
    let endOffset := (head + 1).toNat
    if endOffset = 0 then .error ()
    else if endOffset > tail.length + 1 then .ok none
    else .ok (some (some (tail.take head.toNat, cap - 1),
                    some (tail.drop head.toNat, cap - endOffset)))
  | _ => .ok none

theorem readLength_wrap (tail : List (BitVec 8)) (cap : Nat) :
    readUint8LengthPrefixed (some ((255 : BitVec 8) :: tail, cap)) = .error () := rfl

theorem readLength_empty (cap : Nat) :
    readUint8LengthPrefixed (some ([], cap)) = .ok none := rfl

private theorem readLength_endOffset (head : BitVec 8) (withinByte : head.toNat < 255) :
    (head + 1).toNat = head.toNat + 1 := by
  rw [BitVec.toNat_add]
  exact Nat.mod_eq_of_lt (by simpa using Nat.succ_lt_succ withinByte)

theorem readLength_short (head : BitVec 8) (tail : List (BitVec 8)) (cap : Nat)
    (withinByte : head.toNat < 255) (short : tail.length < head.toNat) :
    readUint8LengthPrefixed (some (head :: tail, cap)) = .ok none := by
  simp only [readUint8LengthPrefixed, readLength_endOffset head withinByte]
  rw [ite_eq_right (by omega), ite_eq_left (by omega)]

theorem readLength_success (head : BitVec 8) (tail : List (BitVec 8)) (cap : Nat)
    (withinByte : head.toNat < 255) (available : head.toNat ≤ tail.length) :
    readUint8LengthPrefixed (some (head :: tail, cap)) =
      .ok (some (some (tail.take head.toNat, cap - 1),
                 some (tail.drop head.toNat, cap - (head.toNat + 1)))) := by
  simp only [readUint8LengthPrefixed, readLength_endOffset head withinByte]
  rw [ite_eq_right (by omega), ite_eq_right (by omega)]

end GoLean.Math.RandV2
