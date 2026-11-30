import GoLean.Go.Constant.FractionParts

namespace GoLean.Go.Constant

/-- Exact dispatch for the integer and bounded rational operations in
    Go 1.27.0 go/constant/value.go:285–305, 1128–1228 and 1299–1302. -/
inductive ExactOperand where
  | unknown
  | integer (n : Int)
  | rational (terms : FractionTerms)

inductive ExactResult where
  | unknown
  | integer (tagged : IntegerValue)
  | rational (terms : FractionTerms)
  | zeroDenominator

private def normalize (numerator denominator : Int) : FractionTerms :=
  let d := denominator.natAbs
  let common := numerator.natAbs.gcd d
  let n := if denominator < 0 then -numerator else numerator
  ⟨n / Int.ofNat common, d / common⟩

private def asFraction : ExactOperand → FractionTerms
  | .unknown => ⟨0, 1⟩
  | .integer n => ⟨n, 1⟩
  | .rational x => x

private def exactArithmetic (integerOp : Int → Int → Int)
    (fractionOp : FractionTerms → FractionTerms → FractionTerms) :
    ExactOperand → ExactOperand → ExactResult
  | .unknown, _ | _, .unknown => .unknown
  | .integer a, .integer b => .integer (makeInt (integerOp a b))
  | a, b => .rational (fractionOp (asFraction a) (asFraction b))

def addExact := exactArithmetic (· + ·) (fun a b =>
  normalize (a.n * Int.ofNat b.d + b.n * Int.ofNat a.d) (Int.ofNat (a.d * b.d)))

def subExact := exactArithmetic (· - ·) (fun a b =>
  normalize (a.n * Int.ofNat b.d - b.n * Int.ofNat a.d) (Int.ofNat (a.d * b.d)))

def mulExact := exactArithmetic (· * ·) (fun a b =>
  normalize (a.n * b.n) (Int.ofNat (a.d * b.d)))

def quoExact : ExactOperand → ExactOperand → ExactResult
  | .unknown, _ | _, .unknown => .unknown
  | a, b =>
    let x := asFraction a
    let y := asFraction b
    if y.n == 0 then .zeroDenominator
    else .rational (normalize (x.n * Int.ofNat y.d) (y.n * Int.ofNat x.d))

theorem addExact_integers (a b : Int) :
    addExact (.integer a) (.integer b) = .integer (makeInt (a+b)) := rfl
theorem subExact_integers (a b : Int) :
    subExact (.integer a) (.integer b) = .integer (makeInt (a-b)) := rfl
theorem mulExact_integers (a b : Int) :
    mulExact (.integer a) (.integer b) = .integer (makeInt (a*b)) := rfl
theorem quoExact_zero (a : Int) :
    quoExact (.integer a) (.integer 0) = .zeroDenominator := rfl

end GoLean.Go.Constant
