import GoLean.Math.Big.IntExponent

namespace GoLean.Math.Big.ModInverse

inductive Result where
  | value (value : Nat)
  | noInverse
  | divideByZero
  | nilPointer
deriving Repr, DecidableEq

def intModInverse (receiver : Bool) (base modulus : Int) : Result :=
  if modulus == 0 && base < 0 then .divideByZero
  else
    let candidate :=
      if modulus == 0 then
        if base == 1 then some 1 else none
      else IntExponent.inverse base modulus.natAbs
    match candidate with
    | none => .noInverse
    | some value => if receiver then .value value else .nilPointer

def natModInverse (base modulus : Nat) : Result :=
  match intModInverse true (Int.ofNat base) (Int.ofNat modulus) with
  | .noInverse => .nilPointer
  | result => result

theorem intModInverse_negativeModulus :
    intModInverse true (-2) (-5) = .value 2 := by decide

theorem intModInverse_zeroModulus :
    intModInverse true 1 0 = .value 1 ∧
      intModInverse true (-1) 0 = .divideByZero ∧
      intModInverse true 2 0 = .noInverse := by decide

theorem natModInverse_notCoprime :
    natModInverse 2 4 = .nilPointer := by decide

end GoLean.Math.Big.ModInverse
