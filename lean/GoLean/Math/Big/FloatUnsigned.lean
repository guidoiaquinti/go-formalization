import GoLean.Math.Big.FloatRound

namespace GoLean.Math.Big.FloatUnsigned

open FloatRound (State setExpAndRound)

structure Operand where
  mantissa : Nat
  words : Nat
  exponent : Int

private def normalize (width : Nat) (z : State) (value : Nat)
    (scale : Int) (sticky : Bool) : State :=
  let bits := value.log2 + 1
  let words := (bits + width - 1) / width
  let mantissa := value * 2 ^ (words * width - bits)
  setExpAndRound width {z with words, mantissa} (scale + Int.ofNat bits) sticky

private def rightPoint (width : Nat) (x : Operand) : Int :=
  x.exponent - Int.ofNat (x.words * width)

private def align (width : Nat) (x y : Operand) : Nat × Nat × Int :=
  let a := rightPoint width x
  let b := rightPoint width y
  let start := min a b
  (x.mantissa * 2 ^ (a - start).toNat, y.mantissa * 2 ^ (b - start).toNat, start)

/-- Go 1.27.0 math/big/float.go:1212–1260. Input signs do not
    contribute to the exact sum or to the rounding decision. -/
def uadd (width : Nat) (z : State) (x y : Operand) : State :=
  let (a,b,scale) := align width x y
  normalize width z (a+b) scale false

/-- Go 1.27.0 math/big/float.go:1266–1313, for ordered magnitudes. -/
def usub (width : Nat) (z : State) (x y : Operand) : State :=
  let (a,b,scale) := align width x y
  if a == b then {z with accuracy := 0, form := 0, negative := false, words := 0, mantissa := 0}
  else normalize width z (a-b) scale false

/-- Go 1.27.0 math/big/float.go:1319–1336. The square and multiply
    branches compute the same product on identical inputs. -/
def umul (width : Nat) (z : State) (x y : Operand) : State :=
  normalize width z (x.mantissa * y.mantissa) (rightPoint width x + rightPoint width y) false

/-- Go 1.27.0 math/big/float.go:1342–1387. The extra quotient word
    guarantees at least the rounding bit; the remainder supplies sticky. -/
def uquo (width : Nat) (z : State) (x y : Operand) : State :=
  let extra := z.precision / width + 1 + y.words - x.words
  let numerator := x.mantissa * 2 ^ (extra * width)
  let scale := rightPoint width x - rightPoint width y - Int.ofNat (extra * width)
  normalize width z (numerator / y.mantissa) scale (numerator % y.mantissa != 0)

theorem usub_alias_zero (width : Nat) (z : State) (x : Operand) :
    (usub width z x x).form = 0 ∧ (usub width z x x).negative = false := by
  simp [usub, align]

def one : Operand := ⟨2^63, 1, 1⟩
def threeQuarters : Operand := ⟨3*2^62, 1, 0⟩
def exampleReceiver : State := ⟨0, false, 4, 0, 0, -1, 0, 0⟩

theorem uadd_exact : (uadd 64 exampleReceiver one one).exponent = 2 := rfl
theorem umul_exact : (umul 64 exampleReceiver threeQuarters one).accuracy = 0 := rfl
theorem uquo_inexact : (uquo 64 exampleReceiver one threeQuarters).accuracy = 1 := rfl

end GoLean.Math.Big.FloatUnsigned
