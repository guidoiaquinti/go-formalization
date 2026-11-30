import GoLean.Math.Big.NatMul

namespace GoLean.Math.Big.NatScalar

open NatMul (pack mulAddWW)

private def climb (base limit : Nat) : Nat → Nat → Nat → Nat × Nat
  | 0, value, count => (value,count)
  | fuel+1, value, count =>
    if value <= limit then climb base limit fuel (base*value) (count+1)
    else (value,count)

/-- Go 1.27.0 math/big/natconv.go:32–41. On bases at least two,
    at most width power multiplications fit in a native word. -/
def maxPow (width base : Nat) : Nat × Nat :=
  climb base ((2^width-1)/base) width base 1

private def peasant (modulus : Nat) : Nat → Nat → Nat → Nat → Nat
  | 0, _, _, product => product
  | fuel+1, base, exponent, product =>
    if exponent == 0 then product
    else
      let next := if exponent % 2 == 0 then product else product*base % modulus
      peasant modulus fuel (base*base % modulus) (exponent/2) next

/-- Go 1.27.0 math/big/natconv.go:43–57. Multiplication wraps at the
    native word width and nonpositive exponents return one. -/
def pow (width base : Nat) (exponent : Int) : Nat :=
  peasant (2^width) (exponent.toNat.log2+1) base exponent.toNat 1

/-- Go 1.27.0 math/big/int.go:811–814. The sign field is assigned
    independently of whether the resulting magnitude is zero. -/
def mulW (z : NatStorage w) (x : List (BitVec w)) (negative factorNegative : Bool)
    (factor : BitVec w) : NatStorageResult w × Bool :=
  (mulAddWW z x factor 0,negative != factorNegative)

/-- Go 1.27.0 math/big/nat.go:44–47. -/
def natString (x : List (BitVec w)) : String :=
  "0x" ++ String.ofList (Nat.toDigits 16 (pack x))

theorem maxPow_eight : maxPow 8 3 = (243,5) := rfl
theorem pow_wrap : pow 8 16 2 = 0 := rfl
theorem mulW_zero_sign (z : NatStorage w) (x : List (BitVec w)) :
    (mulW z x true false 0).2 = true := rfl
theorem natString_zero : natString ([] : List (BitVec 64)) = "0x0" := rfl

end GoLean.Math.Big.NatScalar
