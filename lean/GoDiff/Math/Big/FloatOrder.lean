import GoLean.Math.Big.FloatOrder
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatOrder

private def view (form negative exp high low limbs : Int) : View :=
  let kind := match form with
    | 0 => .zero
    | 1 => .finite
    | _ => .infinite
  let mantissa := if limbs == 2 then high.toNat * 2^64 + low.toNat else high.toNat
  ⟨kind, negative != 0, exp, mantissa, 64 * limbs.toNat⟩

def main : IO Unit := runTuple fun row => do
  let [xf, xs, xe, xh, xl, xn, yf, ys, ye, yh, yl, yn] := row |
    throw (IO.userError "expected Float ordering pair")
  let x := view xf xs xe xh xl xn
  let y := view yf ys ye yh yl yn
  let unsigned := if xf == 1 && yf == 1 then toString (ucmp x y) else "-"
  return s!"{ord x}|{ord y}|{cmp x y}|{unsigned}"
