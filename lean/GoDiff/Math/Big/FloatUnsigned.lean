import GoLean.Math.Big.FloatUnsigned
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatUnsigned
open GoLean.Math.Big.FloatRound (State)

def main : IO Unit := runTuple fun row => do
  let [width,negative,precision,mode,oldExp,xm,xn,xe,ym,yn,ye] := row
    | throw (IO.userError "expected unsigned magnitude operands")
  let z : State := ⟨0, negative != 0, precision.toNat, mode.toNat, oldExp, -1, 0, 0⟩
  let x : Operand := ⟨xm.toNat, xn.toNat, xe⟩
  let y : Operand := ⟨ym.toNat, yn.toNat, ye⟩
  let w := width.toNat
  let wire := fun (s : State) => s!"{s.form}:{if s.negative then 1 else 0}:{s.exponent}:{s.accuracy}:{s.words}:{s.mantissa}"
  return String.intercalate "|" [wire (uadd w z x y), wire (usub w z x y), wire (umul w z x y), wire (uquo w z x y)]
