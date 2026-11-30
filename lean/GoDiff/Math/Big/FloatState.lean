import GoLean.Math.Big.FloatState
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState

private def makeState (kind sign significand exponent precision mode accuracy : Int) : State :=
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite significand.toNat exponent
    | _ => .infinity
  ⟨magnitude, sign != 0, precision.toNat, mode.toNat, accuracy⟩

private def render (x : State) : String :=
  let magnitude :=
    match x.magnitude with
    | .zero => "0"
    | .infinity => "inf"
    | .finite sig e =>
      let n := sig * 2 ^ e.toNat
      let d := 2 ^ (-e).toNat
      let g := n.gcd d
      s!"{n/g}/{d/g}"
  s!"{magnitude}:{x.negative}:{x.precision}:{x.mode}:{x.accuracy}"

def main : IO Unit := runTuple fun row => do
  let [xk, xs, xm, xe, xp, xr, xa, zk, zs, zm, ze, zp, zr, za, alias, mode, sign] := row |
    throw (IO.userError "expected Float state pair")
  let x := makeState xk xs xm xe xp xr xa
  let z := if alias != 0 then x else makeState zk zs zm ze zp zr za
  let same := alias != 0
  return String.intercalate "|" ([
    set z x same, copy z x same, abs z x same, neg z x same,
    setInf z (sign != 0), setMode z mode.toNat].map render)
