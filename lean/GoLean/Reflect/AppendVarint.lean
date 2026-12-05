import GoLean.Encoding.Binary.VarintAppend

namespace GoLean.Reflect.AppendVarint

open GoLean.Encoding.Binary (AppendWordResult appendUvarint uvarintBytes)

/-- Go 1.27.0, src/reflect/type.go:2796–2802. The uintptr argument is
zero-extended to the existing unsigned varint model's 64-bit carrier.
Backing starts at the caller's slice base; length is its visible prefix. -/
def appendVarint (word : BitVec 64) (length : Nat) (backing : List (BitVec 8)) :
    AppendWordResult :=
  appendUvarint word length backing

theorem appendVarint_payload (word : BitVec 64) (length : Nat) (backing : List (BitVec 8)) :
    (appendVarint word length backing).output = backing.take length ++ uvarintBytes word.toNat :=
  GoLean.Encoding.Binary.appendUvarint_payload word length backing

theorem appendVarint_reused (word : BitVec 64) (length : Nat) (backing : List (BitVec 8)) :
    (appendVarint word length backing).reused =
      decide (length + (uvarintBytes word.toNat).length ≤ backing.length) :=
  GoLean.Encoding.Binary.appendUvarint_reused word length backing

theorem appendVarint_backing (word : BitVec 64) (length : Nat) (backing : List (BitVec 8)) :
    (appendVarint word length backing).originalBacking =
      let written := (uvarintBytes word.toNat).take (backing.length - length)
      backing.take length ++ written ++ backing.drop (length + written.length) :=
  GoLean.Encoding.Binary.appendUvarint_backing word length backing

theorem appendVarint_one_byte (word : BitVec 64) (length : Nat) (backing : List (BitVec 8))
    (small : word.toNat < 128) :
    (appendVarint word length backing).output = backing.take length ++ [BitVec.ofNat 8 word.toNat] := by
  rw [appendVarint_payload, uvarintBytes, ite_eq_left small]

theorem appendVarint_continues (word : BitVec 64) (length : Nat) (backing : List (BitVec 8))
    (large : 128 ≤ word.toNat) :
    (appendVarint word length backing).output =
      backing.take length ++ (BitVec.ofNat 8 (128 + word.toNat % 128) :: uvarintBytes (word.toNat / 128)) := by
  rw [appendVarint_payload, uvarintBytes, ite_eq_right (Nat.not_lt.mpr large)]

end GoLean.Reflect.AppendVarint
