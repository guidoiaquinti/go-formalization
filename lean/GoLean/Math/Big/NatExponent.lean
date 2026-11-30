import GoLean.Math.Big.WordExponent

namespace GoLean.Math.Big.NatExponent

open WordExponent (powMod)

def expNNMontgomery (base exponent modulus : Nat) : Nat :=
  powMod base exponent modulus

def expNNMontgomeryEven (base exponent modulus : Nat) : Nat :=
  powMod base exponent modulus

def expNN (base exponent modulus : Nat) : Nat :=
  if modulus == 0 then WordExponent.expWW base exponent
  else powMod base exponent modulus

theorem expNNMontgomery_fixed :
    expNNMontgomery 300 5 257 = 74 := by decide

theorem expNNMontgomeryEven_fixed :
    expNNMontgomeryEven 11 23 168 = 107 := by decide

theorem expNN_noModulus (base exponent : Nat) :
    expNN base exponent 0 = WordExponent.expWW base exponent := rfl

theorem expNN_unitModulus :
    expNN 0 0 1 = 0 := by decide

end GoLean.Math.Big.NatExponent
