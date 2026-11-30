import GoLean.Math.Big.RatArithmetic
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big

private def wire (s : RatValue) :=
  s!"{s.numerator}/{if s.denominator == 0 then 1 else s.denominator}:{s.denominator != 0}"

private def updateWire (u : RatUpdate) :=
  (if u.failed then "panic:" else "ok:") ++ wire u.state

def main : IO Unit := runTuple fun row => do
  let [a, b, c, d, same, profile] := row | throw (IO.userError "expected rational words and profile")
  let x : RatValue := ⟨a, b.toNat⟩
  let y : RatValue := if same == 1 then x else ⟨c, d.toNat⟩
  let old : RatValue := if profile == 1 then x else if profile == 2 then y else ⟨-7, 9⟩
  return String.intercalate "|" [wire (ratSet x), wire (ratAbs x), wire (ratNeg x),
    updateWire (ratInv old x), toString (ratCmp x y), wire (ratAdd x y),
    wire (ratSub x y), wire (ratMul x y (same == 1)), updateWire (ratQuo old x y)]
