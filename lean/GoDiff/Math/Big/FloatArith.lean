import GoLean.Math.Big.FloatArith
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatArith

private def operand (kind sign sig exp precision mode : Int) : State :=
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite sig.toNat exp
    | _ => .infinity
  ⟨magnitude,sign != 0,precision.toNat,mode.toNat,0⟩

private def wire (r : Result) : String :=
  let z := r.state
  let m := match z.magnitude with
    | .zero => "0"
    | .infinity => "inf"
    | .finite n e =>
      let numerator := n * 2^e.toNat
      let denominator := 2^(-e).toNat
      let factor := numerator.gcd denominator
      s!"{numerator/factor}/{denominator/factor}"
  s!"{r.failure.getD ""}:{m}:{z.negative}:{z.precision}:{z.mode}:{z.accuracy}"

def main : IO Unit := runTuple fun row => do
  let [xf,xs,xm,xe,xp,xr,yf,ys,ym,ye,yp,yr,zp,zr,dest,same] := row |
    throw (IO.userError "expected Float arithmetic fixture")
  let x := operand xf xs xm xe xp xr
  let y := if same != 0 then x else operand yf ys ym ye yp yr
  let z := if dest == 1 then x else if dest == 2 then y else operand 0 0 0 0 zp zr
  return String.intercalate "|" ([add z x y,sub z x y,mul z x y].map wire)
