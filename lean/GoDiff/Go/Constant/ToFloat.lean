import GoLean.Go.Constant.ToFloat
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def termsText (terms : FractionTerms) : String := s!"{terms.n}/{terms.d}"

private def observe : Except String FloatConversion → String
  | .error message => "panic:" ++ message
  | .ok .unknown => "unknown"
  | .ok (.rational terms retained) => s!"rat:{termsText terms}:{retained}"
  | .ok (.floating value prec retained) =>
    let (text, negativeZero) := match value with
      | .finite terms negZero => (termsText terms, negZero)
      | .infinity negative => (if negative then "-Inf" else "+Inf", false)
    s!"float:{text}:{prec}:{retained}:{negativeZero}"

def main : IO Unit := runTuple fun row => do
  let [tag, mode, numerator, denominator] := row |
    throw (IO.userError "expected operand tag, complex mode and canonical terms")
  let terms : FractionTerms := ⟨numerator, denominator.toNat⟩
  let operand : FloatOperand := match tag.toNat with
    | 0 => .small (BitVec.ofInt 64 numerator)
    | 1 => .wide numerator
    | 2 => .rational terms
    | 3 => .floating (.finite terms false) 79
    | 4 => .floating (.finite ⟨0, 1⟩ true) 79
    | 5 => .floating (.infinity (numerator < 0)) 79
    | 6 => .unknown
    | 7 => .other "true"
    | _ => .other "<nil>"
  let neutral : FloatOperand := .floating (.finite ⟨0, 1⟩ true) 79
  let input : FloatOperand := match mode.toNat with
    | 0 => operand
    | 1 => .complex operand neutral
    | 2 => .complex operand (.small 1)
    | 3 => .complex (.complex operand (.small 0)) (.complex neutral (.small 0))
    | 4 => .complex operand .unknown
    | _ => .complex operand (.other "true")
  return observe (toFloatConstant input)
