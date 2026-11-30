import GoLean.Go.Constant.ExactArithmetic
import GoLean.Go.Constant.Match
import GoLean.Math.Big.FloatArith
import GoLean.Math.Big.FloatQuotient
import GoLean.Math.Big.IntBitwise

namespace GoLean.Go.Constant

open GoLean.Math.Big
open FloatState (State)

inductive BinaryValue where
  | invalid | unknown
  | boolean (value : Bool)
  | text (value : List UInt8)
  | small (word : BitVec 64)
  | integer (value : Int)
  | rational (value : FractionTerms)
  | floating (value : State)
  | complex (real imaginary : BinaryValue)

inductive BinaryOperator where
  | add | sub | mul | quo | integerQuo | rem | and | or | xor | andNot | land | lor | invalid

private def carrier : BinaryValue → Carrier
  | .invalid => .invalid
  | .unknown => .unknown
  | .boolean _ => .boolean
  | .text _ => .text
  | .small _ => .small
  | .integer _ => .integer
  | .rational _ => .rational
  | .floating _ => .floating
  | .complex .. => .complex

private def target : State := ⟨.zero, false, 512, 0, 0⟩

private def promote (kind : Carrier) (value : BinaryValue) : BinaryValue :=
  match kind, value with
  | .integer, .small word => .integer word.toInt
  | .rational, .small word => .rational ⟨word.toInt, 1⟩
  | .rational, .integer n => .rational ⟨n, 1⟩
  | .floating, .small word => .floating (FloatConstruct.setInt target word.toInt)
  | .floating, .integer n => .floating (FloatConstruct.setInt target n)
  | .floating, .rational r => .floating (FloatQuotient.setRat target r.n r.d)
  | .complex, _ => .complex value (.small 0)
  | _, _ => value

private def matched (x y : BinaryValue) : BinaryValue × BinaryValue :=
  let (left, right) := matchValues ⟨carrier x, 0, false⟩ ⟨carrier y, 1, false⟩
  let get (operand : MatchingOperand) :=
    let value := if operand.source = 0 then x else y
    if operand.promoted then promote operand.carrier value else value
  (get left, get right)

private def compact (n : Int) : BinaryValue :=
  match makeInt n with
  | .small word => .small word
  | .large value => .integer value
  | _ => .unknown

private def fraction (f : FractionTerms) : BinaryValue :=
  if f.n.natAbs.log2 < 4095 && f.d.log2 < 4095 then .rational f
  else .floating (FloatQuotient.setRat target f.n f.d)

private def exactFraction (op : BinaryOperator) (a b : ExactOperand) : Option BinaryValue :=
  let result := match op with
    | .add => addExact a b
    | .sub => subExact a b
    | .mul => mulExact a b
    | .quo => quoExact a b
    | _ => .zeroDenominator
  match result with
  | .rational r => some (fraction r)
  | .integer (.small n) => some (.small n)
  | .integer (.large n) => some (.integer n)
  | .unknown => some .unknown
  | _ => none

private def integerOp (small : Bool) (op : BinaryOperator) (a b : Int) : Option BinaryValue :=
  match op with
  | .add => some (compact (a + b))
  | .sub => some (compact (a - b))
  | .mul => some (compact (a * b))
  | .quo => exactFraction .quo (.integer a) (.integer b)
  | .integerQuo =>
    if b == 0 then none
    else if small then some (.small (BitVec.ofInt 64 (a.tdiv b)))
    else some (compact (a.tdiv b))
  | .rem => if b == 0 then none else some (compact (a.tmod b))
  | .and => some (compact (intAnd a b))
  | .or => some (compact (intOr a b))
  | .xor => some (compact (intXor a b))
  | .andNot => some (compact (intAndNot a b))
  | _ => none

private def floatResult (fault : Option String) (state : State) : Option BinaryValue :=
  if fault.isSome then none
  else some (match state.magnitude with
    | .zero => .floating target
    | .infinity => .unknown
    | .finite .. => .floating state)

private def floatOp (op : BinaryOperator) (a b : State) : Option BinaryValue :=
  match op with
  | .add => let result := FloatArith.add target a b; floatResult result.failure result.state
  | .sub => let result := FloatArith.sub target a b; floatResult result.failure result.state
  | .mul => let result := FloatArith.mul target a b; floatResult result.failure result.state
  | .quo => let (fault, result) := FloatQuotient.quo target a b; floatResult fault result
  | _ => none

private def complexResult (re im : BinaryValue) : BinaryValue :=
  match re, im with
  | .unknown, _ | _, .unknown => .unknown
  | _, _ => .complex re im

private def dispatch : Nat → BinaryOperator → BinaryValue → BinaryValue → Option BinaryValue
  | 0, _, _, _ => none
  | fuel+1, op, x, y =>
    match matched x y with
    | (.unknown, _) => some .unknown
    | (.boolean a, .boolean b) => match op with
      | .land => some (.boolean (a && b))
      | .lor => some (.boolean (a || b))
      | _ => none
    | (.text a, .text b) => match op with
      | .add => some (.text (a ++ b))
      | _ => none
    | (.small a, .small b) => integerOp true op a.toInt b.toInt
    | (.integer a, .integer b) => integerOp false op a b
    | (.rational a, .rational b) => exactFraction op (.rational a) (.rational b)
    | (.floating a, .floating b) => floatOp op a b
    | (.complex a b, .complex c d) =>
      let bin := dispatch fuel
      match op with
      | .add => return complexResult (← bin .add a c) (← bin .add b d)
      | .sub => return complexResult (← bin .sub a c) (← bin .sub b d)
      | .mul => do
        let ac ← bin .mul a c
        let bd ← bin .mul b d
        let bc ← bin .mul b c
        let ad ← bin .mul a d
        return complexResult (← bin .sub ac bd) (← bin .add bc ad)
      | .quo => do
        let ac ← bin .mul a c
        let bd ← bin .mul b d
        let bc ← bin .mul b c
        let ad ← bin .mul a d
        let cc ← bin .mul c c
        let dd ← bin .mul d d
        let denom ← bin .add cc dd
        let re ← bin .add ac bd
        let re ← bin .quo re denom
        let im ← bin .sub bc ad
        let im ← bin .quo im denom
        return complexResult re im
      | _ => none
    | _ => none

/-- Two dispatch levels suffice for constants with non-complex real and imaginary parts.
    None represents a Go panic, independent of its runtime payload. -/
def binaryOp (op : BinaryOperator) (x y : BinaryValue) : Option BinaryValue :=
  dispatch 2 op x y

theorem binaryOp_forceQuo_min :
    binaryOp .integerQuo (.small 0x8000000000000000) (.small 0xffffffffffffffff) =
      some (.small 0x8000000000000000) := rfl

theorem binaryOp_unknown_integer (op : BinaryOperator) (n : Int) :
    binaryOp op .unknown (.integer n) = some .unknown := rfl

theorem binaryOp_bool_and (a b : Bool) :
    binaryOp .land (.boolean a) (.boolean b) = some (.boolean (a && b)) := rfl

theorem binaryOp_text_add (a b : List UInt8) :
    binaryOp .add (.text a) (.text b) = some (.text (a ++ b)) := rfl

end GoLean.Go.Constant
