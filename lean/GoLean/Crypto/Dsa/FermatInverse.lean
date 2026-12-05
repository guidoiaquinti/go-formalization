import GoLean.Math.Big.WordExponent

namespace GoLean.Crypto.Dsa

/-- Go 1.27.0 crypto/dsa/dsa.go:197–201. On moduli at least two,
reduce the signed base and exponentiate with the nonnegative exponent p−2. -/
def fermatInverse (k : Int) (p : Nat) : Nat :=
  GoLean.Math.Big.WordExponent.powMod (k % Int.ofNat p).toNat (p - 2) p

theorem fermatInverse_two (k : Int) : fermatInverse k 2 = 1 := by
  rfl

theorem fermatInverse_composite : fermatInverse 2 9 = 2 := by decide

end GoLean.Crypto.Dsa
