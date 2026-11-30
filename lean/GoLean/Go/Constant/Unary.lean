import GoLean.Go.Constant.FractionParts

namespace GoLean.Go.Constant

/-- Value representations used by Go 1.27.0 go/constant/value.go:305–324 and 975–1039. -/
inductive UnaryValue where
  | unknown
  | boolean (value : Bool)
  | text
  | integer (value : IntegerValue)
  | rational (value : FractionTerms)
  | floating (exact : FractionTerms)
  | infinity (negative : Bool)
  | complex (re im : UnaryValue)

inductive UnaryOperator where
  | plus | negate | complement | logicalNot | other

private def integerPayload : IntegerValue → Option Int
  | .small x => some x.toInt
  | .large n => some n
  | _ => none

private def isUnknown : UnaryValue → Bool
  | .unknown => true
  | _ => false

private def negated : UnaryValue → Option UnaryValue
  | .unknown => some .unknown
  | .integer value => (integerPayload value).map fun n => .integer (makeInt (-n))
  | .rational r => some (.rational ⟨-r.n, r.d⟩)
  | .floating r => some (.floating ⟨-r.n, r.d⟩)
  | .infinity _ => some .unknown
  | .complex r i => do
    let re ← negated r
    let im ← negated i
    return if isUnknown re || isUnknown im then .unknown else .complex re im
  | _ => none

def unaryOp (op : UnaryOperator) (value : UnaryValue) (precision : Nat) : Option UnaryValue :=
  match op, value with
  | .other, _ => none
  | _, .unknown => some .unknown
  | .plus, .boolean _ | .plus, .text => none
  | .plus, v => some v
  | .negate, v => negated v
  | .complement, .integer v => (integerPayload v).map fun n =>
    let z := -n - 1
    .integer (makeInt (if precision == 0 then z else z % Int.ofNat (2 ^ precision)))
  | .logicalNot, .boolean v => some (.boolean (!v))
  | _, _ => none

theorem unaryOp_minInt :
    unaryOp .negate (.integer (.small 0x8000000000000000)) 0 =
      some (.integer (.large 9223372036854775808)) := rfl
theorem unaryOp_masked_zero :
    unaryOp .complement (.integer (.small 0)) 4 = some (.integer (.small 15)) := rfl
theorem unaryOp_not_bool (b : Bool) (p : Nat) :
    unaryOp .logicalNot (.boolean b) p = some (.boolean (!b)) := rfl
theorem unaryOp_negate_inf (b : Bool) (p : Nat) :
    unaryOp .negate (.infinity b) p = some .unknown := rfl

end GoLean.Go.Constant
