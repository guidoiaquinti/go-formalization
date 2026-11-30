import GoLean.Go.Constant.Make
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def wire (out : MadeConstant) : String :=
  match out with
  | .unknown => "unknown"
  | .panic => "panic"
  | .bool b => s!"bool:{b}"
  | .string b => "string:" ++ String.intercalate "," (b.map toString)
  | .integer (.small w) _ => s!"small:{w.toInt}"
  | .integer (.large n) retained => s!"large:{n}:{retained}"
  | .integer _ _ => "invalid"
  | .rational v => s!"rat:{v.n}/{v.d}"
  | .floating v retained => s!"float:{v.n}/{v.d}:{retained}"

def main : IO Unit := runTuple fun row => do
  let tag :: n :: d :: raw := row | throw (IO.userError "expected constructor inputs")
  let value := normalizedFraction n d.toNat
  let request : MakeInput :=
    match tag with
    | 0 => .bool (n != 0)
    | 1 => .string (raw.map Int.toNat)
    | 2 => .int64 (BitVec.ofInt 64 n)
    | 3 => .bigInt (some n)
    | 4 => .bigRat (some value)
    | 5 => .bigFloat (some (some value))
    | 6 => .bigFloat (some none)
    | 7 => .bigInt none
    | 8 => .bigRat none
    | 9 => .bigFloat none
    | 11 => .bigFloat (some (some ⟨0, 1⟩))
    | _ => .other
  let direct := if tag == 4 then wire (makeRatConstant value) else "-"
  return wire (makeConstant request) ++ "|" ++ direct
