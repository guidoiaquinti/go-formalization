import GoLean.Go.Constant.ToInt
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def observe : Except String IntConversion → String
  | .error message => "panic:" ++ message
  | .ok ⟨.small word, _⟩ => s!"small:{word.toInt}"
  | .ok ⟨.large n, retained⟩ => s!"wide:{n}:{retained}"
  | .ok _ => "unknown"

def main : IO Unit := runTuple fun row => do
  let [tag, mode, numerator, extra] := row |
    throw (IO.userError "expected operand tag, complex mode, numerator and denominator or shift")
  let dyadic : FractionTerms := ⟨numerator * (2 ^ extra.toNat : Nat), 2 ^ (-extra).toNat⟩
  let operand : FloatOperand := match tag.toNat with
    | 0 => .small (BitVec.ofInt 64 numerator)
    | 1 => .wide numerator
    | 2 => .rational (normalizedFraction numerator extra.toNat)
    | 3 => .floating (.finite dyadic false) 512
    | 4 => .floating (.finite ⟨0, 1⟩ true) 512
    | 5 => .floating (.infinity (numerator < 0)) 512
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
  return observe (toIntConstant input)
