import GoLean.Math.Big.FloatConstruct

namespace GoLean.Math.Big.FloatQuotient

open GoLean.Math.Big.FloatState (State)

private def rescale (n d : Nat) (e : Int) : Nat × Nat :=
  (n * 2 ^ e.toNat, d * 2 ^ (-e).toNat)

private def roundRatio (z : State) (n d : Nat) (offset : Int) : State :=
  let guess := Int.ofNat n.log2 - Int.ofNat d.log2
  let (a,b) := rescale n d (-guess)
  let e := (if a < b then guess - 1 else guess) + offset
  let step := e + 1 - Int.ofNat z.precision
  let (p,q) := rescale n d (offset - step)
  let k := p / q
  let residue := p % q
  let up :=
    residue != 0 &&
      match z.mode with
      | 0 => 2*residue > q || (2*residue == q && k % 2 == 1)
      | 1 => 2*residue ≥ q
      | 2 => false
      | 3 => true
      | 4 => z.negative
      | _ => !z.negative
  let acc := if residue == 0 then 0 else if up != z.negative then 1 else -1
  { z with magnitude := .finite (k + if up then 1 else 0) step, accuracy := acc }

/-- Go 1.27.0 math/big/float.go:1637–1676. The finite branch quantizes
    the exact quotient in the receiver's rounding mode. -/
def quo (z x y : State) : Option String × State :=
  let precision := if z.precision == 0 then max x.precision y.precision else z.precision
  let target := { z with precision, negative := x.negative != y.negative, accuracy := 0 }
  match x.magnitude, y.magnitude with
  | .finite a ae, .finite b be => (none, roundRatio target a b (ae-be))
  | .zero, .zero | .infinity, .infinity =>
    (some "division of zero by zero or infinity by infinity",
      { target with magnitude := .zero, negative := false })
  | .zero, _ | _, .infinity => (none, { target with magnitude := .zero })
  | _, _ => (none, { target with magnitude := .infinity })

/-- Go 1.27.0 math/big/float.go:625–635. The ratio is normalized and its
    denominator is positive. Integral values take the integer path. -/
def setRat (z : State) (n : Int) (d : Nat) : State :=
  if d == 1 then GoLean.Math.Big.FloatConstruct.setInt z n
  else
    let p := max 64 (max (n.natAbs.log2+1) (d.log2+1))
    let precision := if z.precision == 0 then p else z.precision
    roundRatio { z with precision, negative := n < 0 } n.natAbs d 0

theorem quo_zero_zero (z : State) (nx ny : Bool) (px py mx my : Nat) (ax ay : Int) :
    (quo z ⟨.zero,nx,px,mx,ax⟩ ⟨.zero,ny,py,my,ay⟩).1 =
      some "division of zero by zero or infinity by infinity" := rfl

theorem setRat_integral (z : State) (n : Int) :
    setRat z n 1 = GoLean.Math.Big.FloatConstruct.setInt z n := rfl

end GoLean.Math.Big.FloatQuotient
