import GoLean.Go.Constant.FractionParts
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def output : Option IntegerValue → String
  | some (.small word) => s!"s:{word.toInt}"
  | some (.large n) => s!"b:{n}"
  | some .unknown => "unknown"
  | _ => "panic"

def main : IO Unit := runTuple fun fields => do
  let [raw, x, n, d, e, tag, kind] := fields | throw (IO.userError "expected fraction operands")
  let c : FloatClass := if kind == 0 then .zero else if kind == 1 then .infinity else .finite e
  let rat : FractionTerms := ⟨n, d.toNat⟩
  let exact : FractionTerms :=
    if kind < 2 then ⟨0, 1⟩
    else if e ≤ 0 then ⟨if kind == 3 then -1 else 1, 2^(1-e).toNat⟩
    else ⟨(if kind == 3 then -1 else 1) * Int.ofNat (2^(e-1).toNat), 1⟩
  let op : FractionOperand :=
    match tag with
    | 0 => .integer (makeInt x)
    | 1 => .integer (.large (x * 2^64))
    | 2 => .rat rat
    | 3 => .float c exact
    | 4 => .unknown
    | _ => .other
  let represented := match makeFloatValue c with
    | .sharedZero => "shared"
    | .preserved => "preserved"
    | .unknown => "unknown"
  return s!"{smallFloat64Value (BitVec.ofInt 64 raw)}|{smallFloatValue c}|{represented}|{ratExactDisplay rat}|{output (constantNum op)}|{output (constantDenom op)}"
