import GoLean.Go.Constant.FractionParts

namespace GoLean.Go.Constant

/-- Results of construction in Go 1.27.0 go/constant/value.go:285–317, 349–356 and 645–662.
    The retained flag denotes aliasing the original big number. -/
inductive MadeConstant where
  | unknown
  | bool (value : Bool)
  | string (bytes : List Nat)
  | integer (value : IntegerValue) (retained : Bool)
  | rational (value : FractionTerms)
  | floating (value : FractionTerms) (retained : Bool)
  | panic

def normalizedFraction (n : Int) (d : Nat) : FractionTerms :=
  let common := n.natAbs.gcd d
  ⟨n / Int.ofNat common, d / common⟩

private def magnitudeBits (n : Nat) : Nat :=
  if n = 0 then 0 else n.log2 + 1

private def scaleByPower (a b : Nat) (shift : Int) : Nat × Nat :=
  (a * 2 ^ shift.toNat, b * 2 ^ (-shift).toNat)

def roundedRat512 (value : FractionTerms) : FractionTerms :=
  let a := value.n.natAbs
  let b := value.d
  if a = 0 then ⟨0, 1⟩ else
    let guess := Int.ofNat a.log2 - Int.ofNat b.log2
    let (x, y) := scaleByPower a b (-guess)
    let exponent := if x < y then guess - 1 else guess
    let (p, q) := scaleByPower a b (511 - exponent)
    let truncated := p / q
    let twice := 2 * (p % q)
    let rounded := if twice > q || (twice == q && truncated % 2 == 1)
      then truncated + 1 else truncated
    let (n, d) := scaleByPower rounded 1 (exponent - 511)
    let signed := if value.n < 0 then -(Int.ofNat n) else Int.ofNat n
    normalizedFraction signed d

def makeRatConstant (value : FractionTerms) : MadeConstant :=
  if magnitudeBits value.n.natAbs < 4096 && magnitudeBits value.d < 4096 then .rational value
  else .floating (roundedRat512 value) false

inductive MakeInput where
  | bool (value : Bool)
  | string (bytes : List Nat)
  | int64 (value : BitVec 64)
  | bigInt (value : Option Int)
  | bigRat (value : Option FractionTerms)
  | bigFloat (value : Option (Option FractionTerms))
  | other

def makeConstant : MakeInput → MadeConstant
  | .bool b => .bool b
  | .string s => .string s
  | .int64 w => .integer (.small w) false
  | .bigInt (some n) =>
    let result := makeInt n
    .integer result (match result with | .large _ => true | _ => false)
  | .bigRat (some r) => makeRatConstant r
  | .bigFloat (some (some r)) =>
    if r.n = 0 then .floating ⟨0, 1⟩ false else .floating r true
  | .bigFloat (some none) | .other => .unknown
  | .bigInt none | .bigRat none | .bigFloat none => .panic

theorem makeRatConstant_small : makeRatConstant ⟨3, 2⟩ = .rational ⟨3, 2⟩ := rfl
theorem makeConstant_float_zero : makeConstant (.bigFloat (some (some ⟨0, 1⟩))) =
    .floating ⟨0, 1⟩ false := rfl
theorem makeConstant_int64 (word : BitVec 64) :
    makeConstant (.int64 word) = .integer (.small word) false := rfl
theorem makeConstant_unsupported : makeConstant .other = .unknown := rfl

end GoLean.Go.Constant
