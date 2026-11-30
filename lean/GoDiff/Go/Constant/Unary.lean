import GoLean.Go.Constant.Unary
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def operand (tag n d : Int) : UnaryValue :=
  let g := n.natAbs.gcd d.toNat
  let fraction : FractionTerms := ⟨n / Int.ofNat g, d.toNat / g⟩
  match tag with
  | 0 => .unknown
  | 1 => .boolean (n != 0)
  | 2 => .text
  | 3 => .integer (makeInt n)
  | 4 => .rational fraction
  | 5 => .floating fraction
  | _ => .infinity (n < 0)

private def render : UnaryValue → String
  | .unknown => "unknown"
  | .boolean b => s!"bool:{b}"
  | .text => "text"
  | .integer (.small w) => s!"small:{w.toInt}"
  | .integer (.large n) => s!"large:{n}"
  | .integer _ => "invalid"
  | .rational v => s!"rat:{v.n}/{v.d}"
  | .floating v => s!"float:{v.n}/{v.d}"
  | .infinity neg => if neg then "-inf" else "inf"
  | .complex re im => s!"complex:{render re};{render im}"

def main : IO Unit := runTuple fun row => do
  let [kind, tag, n, d, imTag, im, id, bits] := row |
    throw (IO.userError "expected unary operand")
  let v := if tag == 7 then .complex (operand 4 n d) (operand imTag im id) else operand tag n d
  let op : UnaryOperator := match kind with
    | 0 => .plus
    | 1 => .negate
    | 2 => .complement
    | 3 => .logicalNot
    | _ => .other
  return (unaryOp op v bits.toNat).map render |>.getD "panic"
