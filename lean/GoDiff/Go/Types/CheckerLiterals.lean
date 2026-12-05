import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerLiterals

open GoLean.Go.Constant
open GoLean.Go.Types.CheckerLiterals

private def hex (data : List Nat) : String :=
  let digit (n : Nat) := Char.ofNat (if n < 10 then 48+n else 87+n)
  String.ofList (data.flatMap fun b => [digit (b / 16),digit (b % 16)])

def main : IO Unit := runTuple fun row => do
  match row with
  | [0,width,tag,value,integral,integerKind,eligible] =>
    let operand := match tag with
      | 1 => ArrayOperand.undefined
      | 2 => .invalidIdentifier
      | 3 => .variable
      | _ => .constant value (integral == 1) (integerKind == 1) (eligible == 1)
    return match checkerArrayLength width.toNat operand with
      | .ok n => s!"ok:{n}"
      | .error e => s!"{e}:0"
  | 1 :: tag :: raw =>
    let value := checkerBasicLit tag.toNat (raw.map Int.toNat)
    match value with
    | .integer (.small n) => return s!"{tag}:{n.toInt}"
    | .integer (.large n) => return s!"{tag}:{n}"
    | .floating (.rational f) | .imaginary (.rational f) => return s!"{tag}:{f.n}/{f.d}"
    | .string bytes => return s!"{tag}:{hex bytes}"
    | _ => throw (IO.userError "literal outside canonical fixture")
  | [2,op,a,b,rhsOffset] =>
    return match checkerBinary op.toNat a b with
      | .ok (isBool, value) => s!"{isBool}:{value}"
      | .error e => s!"{e}:{rhsOffset}"
  | _ => throw (IO.userError "incomplete checker literal profile")
