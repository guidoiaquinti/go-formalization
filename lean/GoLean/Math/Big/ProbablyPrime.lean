import GoLean.Math.Big.MillerRabin
import GoLean.Math.Big.PrimeLucas

namespace GoLean.Math.Big.ProbablyPrime

inductive Result where
  | probable
  | composite
  | negativeRepetitions
  | unexpected (description : String)
deriving Repr, DecidableEq

private def smallPrimes : List Nat :=
  [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47, 53, 59, 61]

private def divisibilityPrimes : List Nat :=
  [3, 5, 7, 11, 13, 17, 19, 23, 37, 29, 31, 41, 43, 47, 53]

def signedRoundCount (wordBits : Nat) (repetitions : Int) : Int :=
  let next := repetitions + 1
  if Int.ofNat (2 ^ (wordBits - 1)) == next then -next else next

def probablyPrime (wordBits : Nat) (input repetitions : Int) : Result :=
  if repetitions < 0 then .negativeRepetitions
  else if input <= 0 then .composite
  else
    let n := input.toNat
    if n < 64 then if smallPrimes.contains n then .probable else .composite
    else if n % 2 == 0 || divisibilityPrimes.any (fun p => n % p == 0) then .composite
    else match MillerRabin.probablyPrimeMillerRabin wordBits n (signedRoundCount wordBits repetitions) true with
      | .composite => .composite
      | .probable =>
        match PrimeLucas.probablyPrimeLucas n with
        | .probable => .probable
        | .composite => .composite
        | .parameterLimit => .unexpected "Lucas parameter limit"
        | .underflow => .unexpected "Lucas underflow"
      | .underflow => .unexpected "Miller–Rabin underflow"
      | .emptyLimit => .unexpected "Miller–Rabin empty limit"
      | .sampleLimit => .unexpected "Miller–Rabin sample limit"

theorem signedRoundCount_max32 : signedRoundCount 32 2147483647 = -2147483648 := rfl

theorem signedRoundCount_max64 :
    signedRoundCount 64 9223372036854775807 = -9223372036854775808 := rfl

theorem probablyPrime_negativeRepetitions :
    probablyPrime 64 11 (-1) = .negativeRepetitions := rfl

end GoLean.Math.Big.ProbablyPrime
