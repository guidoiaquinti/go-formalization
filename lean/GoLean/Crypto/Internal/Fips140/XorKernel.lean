import GoLean.Crypto.Internal.Fips140.XorBytes

namespace GoLean.Crypto.Internal.Fips140.XorKernel

open XorBytes (Byte)

/-- Go 1.27.0 crypto/internal/fips140/subtle/xor_asm.go:10.
The three active windows have the requested extent. Exact aliases and
disjoint windows are supported; partial overlap is outside the domain. -/
def xorBytes (memory : List Byte) (dst a b n : Nat) : List Byte :=
  let first := (memory.drop a).take n
  let second := (memory.drop b).take n
  memory.take dst ++ first.zipWith (· ^^^ ·) second ++ memory.drop (dst + n)

theorem xorBytes_empty (memory : List Byte) (dst a b : Nat) :
    xorBytes memory dst a b 0 = memory := by simp [xorBytes]

theorem xorBytes_alias (byte : Byte) (rest : List Byte) :
    xorBytes (byte :: rest) 0 0 0 1 = 0 :: rest := by simp [xorBytes]

end GoLean.Crypto.Internal.Fips140.XorKernel
