namespace GoLean.Math.Big.FloatOrder

inductive Form where
  | zero | finite | infinite

structure View where
  form : Form
  negative : Bool
  exp : Int
  mantissa : Nat
  width : Nat

def ord (x : View) : Int :=
  match x.form with
  | .zero => 0
  | .finite => if x.negative then -1 else 1
  | .infinite => if x.negative then -2 else 2

private def compareInt (x y : Int) : Int :=
  if x < y then -1 else if y < x then 1 else 0

def ucmp (x y : View) : Int :=
  if x.exp == y.exp then
    compareInt (x.mantissa * 2^y.width) (y.mantissa * 2^x.width)
  else compareInt x.exp y.exp

def cmp (x y : View) : Int :=
  let ux := ord x
  let uy := ord y
  if ux != uy then compareInt ux uy
  else if ux == -1 then ucmp y x
  else if ux == 1 then ucmp x y
  else 0

theorem ord_negativeInfinity : ord ⟨.infinite, true, 0, 0, 0⟩ = -2 := rfl

theorem ucmp_padded :
    ucmp ⟨.finite, false, 8, 2^63, 64⟩ ⟨.finite, true, 8, 2^127, 128⟩ = 0 := rfl

theorem cmp_signedZeros :
    cmp ⟨.zero, true, 0, 0, 0⟩ ⟨.zero, false, 0, 0, 0⟩ = 0 := rfl

end GoLean.Math.Big.FloatOrder
