import GoLean.Go.Constant.FloatLiteral
import GoLean.Strconv.Unquote

namespace GoLean.Go.Types.CheckerLiterals

open GoLean.Go.Constant

inductive ArrayOperand
  | constant (number : Int) (integral integerType eligible : Bool)
  | undefined | invalidIdentifier | variable

def checkerArrayLength (wordWidth : Nat) (operand : ArrayOperand) : Except String Int :=
  match operand with
  | .undefined => .error "undefined"
  | .invalidIdentifier => .error "invalid"
  | .variable => .error "constant"
  | .constant number integral integerType eligible =>
    if eligible && integral && number >= 0 && number < (2 : Int)^(wordWidth-1) then
      .ok number
    else .error (if integerType then "invalid" else "integer")

def checkerBasicLit (tag : Nat) (bytes : List Nat) : LiteralValue :=
  let token := match tag with
    | 0 => LiteralToken.integer
    | 1 => .floating
    | 2 => .imaginary
    | 3 => .character ((GoLean.Strconv.Unquote.unquoteChar ((bytes.drop 1).take (bytes.length-2)) 39).map (·.value))
    | _ => .string (GoLean.Strconv.Unquote.unquote bytes)
  match makeFromLiteral bytes token 0 with
  | .ok value => value
  | .error _ => .unknown

def checkerBinary (op : Nat) (a b : Int) : Except String (Bool × Int) :=
  match op with
  | 0 => .ok (false,a+b)
  | 1 => .ok (false,a-b)
  | 2 => .ok (false,a*b)
  | 3 => if b == 0 then .error "zero" else .ok (false,a/b)
  | 4 => if b == 0 then .error "zero" else .ok (false,a%b)
  | _ => .ok (true,if a < b then 1 else 0)

theorem checkerArrayLength_negative :
    checkerArrayLength 64 (.constant (-1) true true true) = .error "invalid" := rfl
theorem checkerBasicLit_zero : checkerBasicLit 0 [48] = .integer (.small 0) := rfl
theorem checkerBinary_divZero : checkerBinary 3 1 0 = .error "zero" := rfl

end GoLean.Go.Types.CheckerLiterals
