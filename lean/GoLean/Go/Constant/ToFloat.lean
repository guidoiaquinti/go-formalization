import GoLean.Go.Constant.Make
import GoLean.Go.Constant.IntegerRender
import GoLean.Go.Constant.NumericSign

namespace GoLean.Go.Constant

inductive FloatPayload where
  | finite (terms : FractionTerms) (negativeZero : Bool)
  | infinity (negative : Bool)

inductive FloatOperand where
  | small (word : BitVec 64)
  | wide (integer : Int)
  | rational (terms : FractionTerms)
  | floating (value : FloatPayload) (precision : Nat)
  | complex (real imaginary : FloatOperand)
  | unknown
  | other (printed : String)

inductive FloatConversion where
  | unknown
  | rational (terms : FractionTerms) (retained : Bool)
  | floating (value : FloatPayload) (precision : Nat) (retained : Bool)

private def floatOperandSign : FloatOperand → SignValue
  | .small x => .int64 x.toInt
  | .wide n => .bigInt n
  | .rational terms => .rational terms.n
  | .floating (.finite terms _) _ => .float terms.n
  | .floating (.infinity negative) _ => .float (if negative then -1 else 1)
  | .complex r i => .complex (floatOperandSign r) (floatOperandSign i)
  | .unknown => .unknown
  | .other text => .other text

/-- Go 1.27.0 src/go/constant/value.go. The float terms describe the exact
    value. Receiving a retained result denotes reuse of the input object. -/
def toFloatConstant : FloatOperand → Except String FloatConversion
  | .small word => .ok (.rational ⟨word.toInt, 1⟩ false)
  | .wide integer =>
    if smallInt integer.natAbs then .ok (.rational ⟨integer, 1⟩ false)
    else .ok (.floating (.finite (roundedRat512 ⟨integer, 1⟩) false) 512 false)
  | .rational terms => .ok (.rational terms true)
  | .floating value precision => .ok (.floating value precision true)
  | .complex re im => do
    if (← constantSign (floatOperandSign im)) == 0 then toFloatConstant re
    else return .unknown
  | .unknown | .other _ => .ok .unknown

theorem toFloatConstant_small (word : BitVec 64) :
    toFloatConstant (.small word) = .ok (.rational ⟨word.toInt, 1⟩ false) := rfl

theorem toFloatConstant_wideSmall (integer : Int) (small : smallInt integer.natAbs = true) :
    toFloatConstant (.wide integer) = .ok (.rational ⟨integer, 1⟩ false) := by
  simp [toFloatConstant, small]

theorem toFloatConstant_preservesRat (terms : FractionTerms) :
    toFloatConstant (.rational terms) = .ok (.rational terms true) := rfl

theorem toFloatConstant_preserves (value : FloatPayload) (precision : Nat) :
    toFloatConstant (.floating value precision) =
      .ok (.floating value precision true) := rfl

theorem toFloatConstant_complexZero (re : FloatOperand) :
    toFloatConstant (.complex re (.small 0)) = toFloatConstant re := rfl

theorem toFloatConstant_complexUnknown (re : FloatOperand) :
    toFloatConstant (.complex re .unknown) = .ok .unknown := rfl

theorem toFloatConstant_wide (integer : Int) (large : smallInt integer.natAbs = false) :
    toFloatConstant (.wide integer) =
      .ok (.floating (.finite (roundedRat512 ⟨integer, 1⟩) false) 512 false) := by
  simp [toFloatConstant, large]

end GoLean.Go.Constant
