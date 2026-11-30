import GoLean.Go.Constant.Match
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def carrier : Nat → Carrier
  | 0 => .invalid | 1 => .unknown | 2 => .boolean | 3 => .text
  | 4 => .small | 5 => .integer | 6 => .rational | 7 => .floating | _ => .complex

private def tag : Carrier → Nat
  | .invalid => 0 | .unknown => 1 | .boolean => 2 | .text => 3
  | .small => 4 | .integer => 5 | .rational => 6 | .floating => 7 | .complex => 8

private def wire (v : MatchingOperand) : String :=
  s!"{tag v.carrier}:{v.source}:{if v.promoted then 1 else 0}"

def main : IO Unit := runTuple fun row => do
  let [a, b, lower] := row | throw (IO.userError "expected carrier pair and lower helper flag")
  let x : MatchingOperand := ⟨carrier a.toNat, 0, false⟩
  let y : MatchingOperand := ⟨carrier b.toNat, 1, false⟩
  let (first, second) := matchValues x y
  let extra := if lower == 0 then "-"
    else let (low, high) := matchLower x y
         wire low ++ "/" ++ wire high
  return wire first ++ "/" ++ wire second ++ "|" ++ extra
