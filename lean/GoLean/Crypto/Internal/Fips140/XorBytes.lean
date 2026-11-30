import GoLean.Crypto.Internal.Fips140.Alias

namespace GoLean.Crypto.Internal.Fips140.XorBytes

open GoLean.Crypto.Internal.Fips140.Alias (Slice inexactOverlap)

abbrev Byte := BitVec 8

inductive Result where
  | written (count : Nat) (cells : List Byte)
  | short
  | overlap
  deriving DecidableEq

private def span (cells : List Byte) (view : Slice) (n : Nat) : List Byte :=
  (cells.drop view.base).take n

/-- Go 1.27.0 crypto/internal/fips140/subtle/xor.go:17–30.
The architecture-specific final write is modeled as bytewise XOR after
the two active views pass the exact-or-disjoint overlap checks. -/
def xorBytes (cells : List Byte) (dst x y : Slice) : Result :=
  let n := min x.length y.length
  if n == 0 then .written 0 cells
  else if n > dst.length then .short
  else if inexactOverlap ⟨dst.base, n⟩ ⟨x.base, n⟩ ||
      inexactOverlap ⟨dst.base, n⟩ ⟨y.base, n⟩ then .overlap
  else
    let output := (span cells x n).zipWith (· ^^^ ·) (span cells y n)
    .written n (cells.take dst.base ++ output ++ cells.drop (dst.base + n))

theorem xorBytes_empty (cells : List Byte) (dst x y : Slice)
    (empty : x.length = 0 ∨ y.length = 0) : xorBytes cells dst x y = .written 0 cells := by
  rcases empty with left | right
  · simp [xorBytes, left]
  · simp [xorBytes, right]

theorem xorBytes_short (cells : List Byte) (dst x y : Slice)
    (short : dst.length < min x.length y.length) : xorBytes cells dst x y = .short := by
  have nonempty : min x.length y.length ≠ 0 := by omega
  simp [xorBytes, beq_iff_eq, nonempty, short]

theorem xorBytes_sameByte (byte : Byte) (tail : List Byte) :
    xorBytes (byte :: tail) ⟨0, 1⟩ ⟨0, 1⟩ ⟨0, 1⟩ = .written 1 (0 :: tail) := by
  simp [xorBytes, span, inexactOverlap]

end GoLean.Crypto.Internal.Fips140.XorBytes

namespace GoLean.Crypto.Subtle

/-- Go 1.27.0 crypto/subtle/xor.go:17–19 forwards to the FIPS module. -/
def xorBytes := GoLean.Crypto.Internal.Fips140.XorBytes.xorBytes

theorem xorBytes_short (cells : List (BitVec 8))
    (dst x y : GoLean.Crypto.Internal.Fips140.Alias.Slice)
    (short : dst.length < min x.length y.length) :
    xorBytes cells dst x y = .short :=
  GoLean.Crypto.Internal.Fips140.XorBytes.xorBytes_short cells dst x y short

theorem xorBytes_sameByte (byte : BitVec 8) (tail : List (BitVec 8)) :
    xorBytes (byte :: tail) ⟨0, 1⟩ ⟨0, 1⟩ ⟨0, 1⟩ = .written 1 (0 :: tail) :=
  GoLean.Crypto.Internal.Fips140.XorBytes.xorBytes_sameByte byte tail

end GoLean.Crypto.Subtle
