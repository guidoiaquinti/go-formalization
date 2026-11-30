import GoLean.Go.Constant.ExactArithmetic
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def operand (tag n d : Int) : ExactOperand :=
  match tag with
  | 0 => .integer n
  | 1 => .rational ⟨n, d.toNat⟩
  | _ => .unknown

private def render : ExactResult → String
  | .unknown => "unknown"
  | .zeroDenominator => "panic:division by zero"
  | .rational r => s!"rational:{r.n}/{r.d}"
  | .integer (.small w) => s!"small:{w.toInt}"
  | .integer (.large x) => s!"large:{x}"
  | .integer _ => "-"

def main : IO Unit := runTuple fun row => do
  let [leftTag, an, ad, bt, bn, bd] := row | throw (IO.userError "expected two exact operands")
  let a := operand leftTag an ad
  let b := operand bt bn bd
  return String.intercalate "|" ([addExact, subExact, mulExact, quoExact].map (fun op => render (op a b)))
