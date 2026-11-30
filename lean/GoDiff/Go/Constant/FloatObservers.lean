import GoLean.Go.Constant.FloatObservers
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant
open GoLean.Math.Big.FloatState (State)

private def observe : Except String (Nat × Bool) → String
  | .ok (bits, exact) => s!"{bits}:{exact}"
  | .error text => "panic:" ++ text

def main : IO Unit := runTuple fun row => do
  let [profile, tag, n, d, exp, p] := row |
    throw (IO.userError "expected profile, tag, numerator, denominator, exponent and precision")
  let state : State := match tag.toNat with
    | 3 => ⟨.finite n.natAbs exp, n < 0, p.toNat, 0, 0⟩
    | 4 => ⟨.zero, n < 0, p.toNat, 0, 0⟩
    | _ => ⟨.infinity, n < 0, p.toNat, 0, 0⟩
  let operand : FloatObserverInput := match tag.toNat with
    | 0 => .small (BitVec.ofInt 64 n)
    | 1 => .wide n
    | 2 => .rational ⟨n, d.toNat⟩
    | 3 | 4 | 5 => .floating state
    | 6 => .unknown
    | 7 => .unsupported "true"
    | _ => .unsupported "<nil>"
  let exactText := if tag ≥ 3 && tag ≤ 5 then
    String.fromUTF8! (ByteArray.mk (floatExactString state).toArray) else ""
  let saturates := profile != 0
  return s!"{observe (float32Val saturates operand)}|{observe (float64Val saturates operand)}|{exactText}"
