import Init

namespace GoLean.Math.Big.WordExponent

def expWW (base exponent : Nat) : Nat :=
  if exponent == 0 then 1
  else if base ≤ 1 then base
  else base ^ exponent

private def modPower (modulus : Nat) : Nat → Nat → Nat → Nat → Nat
  | 0, _, _, result => result
  | fuel + 1, factor, exp, result =>
    if exp == 0 then result
    else
      let result := if exp % 2 == 1 then result * factor % modulus else result
      modPower modulus fuel (factor * factor % modulus) (exp / 2) result

def powMod (base exponent modulus : Nat) : Nat :=
  modPower modulus (exponent.log2 + 1) (base % modulus) exponent (1 % modulus)

inductive WindowResult where
  | value (value : Nat)
  | misuse
  | emptyBase
deriving Repr, DecidableEq

def expNNWindowed (wordBits base exponent logModulus : Nat) : WindowResult :=
  if exponent < 2 ^ wordBits then .misuse
  else if base == 0 then .emptyBase
  else if base % 2 == 0 || logModulus == 0 then .value 0
  else if logModulus == 1 then .value 1
  else
    let exp := exponent % 2 ^ (logModulus - 1)
    let modulus := 2 ^ logModulus
    .value (modPower modulus (exp.log2 + 1) (base % modulus) exp 1)

theorem expWW_zeroExponent (base : Nat) : expWW base 0 = 1 := rfl

theorem expNNWindowed_oneWord :
    expNNWindowed 64 3 7 68 = .misuse := rfl

theorem expNNWindowed_mask :
    expNNWindowed 64 3 (2^64 + 5) 4 = .value 3 := rfl

end GoLean.Math.Big.WordExponent
