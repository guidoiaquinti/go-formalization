import GoLean.Go.Constant.FloatPromotion
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def termsText (terms : FractionTerms) : String := s!"{terms.n}/{terms.d}"

def main : IO Unit := runTuple fun row => do
  let [integer, numerator, denominator] := row |
    throw (IO.userError "expected integer and rational terms")
  let rational : FractionTerms := ⟨numerator, denominator.toNat⟩
  return s!"{termsText (promoteIntToFloat integer)}|{termsText (promoteRatToFloat rational)}"
