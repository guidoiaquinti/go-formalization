import GoLean.Math.Big.WordExponent

namespace GoLean.Math.Big.IntExponent

inductive Result where
  | value (value : Int)
  | noInverse
  | nilPointer
deriving Repr, DecidableEq

private def euclid : Nat → Nat → Nat → Int → Int → Nat × Int
  | 0, r, _, t, _ => (r, t)
  | fuel + 1, r, next, t, nextT =>
    if next == 0 then (r, t)
    else euclid fuel next (r % next) nextT (t - Int.ofNat (r / next) * nextT)

def inverse (value : Int) (modulus : Nat) : Option Nat :=
  let m := Int.ofNat modulus
  let (gcd, coefficient) := euclid (2 * modulus.log2 + 3) modulus (value % m).toNat 0 1
  if gcd == 1 then some (coefficient % m).toNat else none

private def signedPower (x : Int) (power exponent modulus : Nat) : Int :=
  let value := if modulus == 0 then WordExponent.expWW power exponent
    else WordExponent.powMod power exponent modulus
  if x < 0 && exponent % 2 == 1 && value != 0 then
    if modulus == 0 then -(Int.ofNat value) else Int.ofNat (modulus - value)
  else Int.ofNat value

-- The pinned source applies the original base sign after using the modular
-- inverse. The negative-base witness records that source behavior.
def exp (receiver : Bool) (x y m : Option Int) (_slow : Bool) : Result :=
  match x, y with
  | some x, some y =>
    let modulus := (m.getD 0).natAbs
    if y < 0 && modulus == 0 then
      if receiver then .value 1 else .nilPointer
    else
      let base := if y < 0 then inverse x modulus else some x.natAbs
      match base with
      | none => .noInverse
      | some base =>
        if receiver then .value (signedPower x base y.natAbs modulus) else .nilPointer
  | _, _ => .nilPointer

def publicExp (receiver : Bool) (x y m : Option Int) : Result :=
  exp receiver x y m false

def expSlow (receiver : Bool) (x y m : Option Int) : Result :=
  exp receiver x y m true

theorem exp_negativeInverseWitness :
    exp true (some (-2)) (some (-1)) (some 5) false = .value 3 := rfl

theorem publicExp_noInverse :
    publicExp true (some 2) (some (-1)) (some 4) = .noInverse := rfl

theorem expSlow_nilModulus (x : Int) :
    expSlow true (some x) (some (-1)) none = .value 1 := rfl

end GoLean.Math.Big.IntExponent
