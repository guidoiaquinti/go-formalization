import GoLean.Hash.Crc64.State

namespace GoLean.Hash.Crc64

/-- Big-endian bytes of a 64-bit CRC or table word. -/
def wordBytes (word : BitVec 64) : List (BitVec 8) :=
  (List.range 8).map fun i => (word >>> (8 * (7-i))).setWidth 8

/-- Go 1.27.0 hash/crc64/crc64.go:192–195. An absent checksum denotes a panic. -/
def sum (digest : Digest Table) (initial : List (BitVec 8)) : Option (List (BitVec 8)) :=
  (sum64 digest).map fun word => initial ++ wordBytes word

/-- Go 1.27.0 hash/crc64/crc64.go:136–139. The copy keeps the table pointer.
An absent result is a nil-receiver panic and false denotes no error. -/
def clone (digest : Digest Table) : Option ((BitVec 64 × Table) × Bool) :=
  digest.map fun state => (state, false)

theorem sum_shape (word : BitVec 64) (table : Table) (initial : List (BitVec 8)) :
    ((sum (some (word, table)) initial).getD []).take initial.length = initial ∧
    ((sum (some (word, table)) initial).getD []).length = initial.length + 8 := by
  simp [sum, sum64, wordBytes]

/-- The wire bytes are the base-256 digits, most significant first. -/
theorem wordBytes_digits (word : BitVec 64) :
    wordBytes word = (List.range 8).map (fun i =>
      BitVec.ofNat 8 (word.toNat / 256 ^ (7 - i))) := by
  unfold wordBytes
  apply List.map_congr_left
  intro i _
  rw [← BitVec.ofNat_toNat, BitVec.toNat_ushiftRight, Nat.shiftRight_eq_div_pow, Nat.pow_mul]

theorem sum_bytes (word : BitVec 64) (table : Table) (initial : List (BitVec 8)) :
    sum (some (word, table)) initial =
      some (initial ++ (List.range 8).map (fun i =>
        BitVec.ofNat 8 (word.toNat / 256 ^ (7 - i)))) := by
  simp [sum, sum64_state, wordBytes_digits]

theorem sum_nil (initial : List (BitVec 8)) :
    sum (none : Digest Table) initial = none := rfl

theorem clone_state (word : BitVec 64) (table : Table) :
    clone (some (word, table)) = some ((word, table), false) := rfl

theorem clone_nil : clone (none : Digest Table) = none := rfl

end GoLean.Hash.Crc64
