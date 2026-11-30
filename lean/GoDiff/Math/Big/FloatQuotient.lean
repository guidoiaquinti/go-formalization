import GoLean.Math.Big.FloatQuotient
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatQuotient

private def readState (kind sign sig offset p mode : Int) : State :=
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite sig.toNat offset
    | _ => .infinity
  ⟨magnitude, sign != 0, p.toNat, mode.toNat, 0⟩

private def render (x : State) : String :=
  let value := match x.magnitude with
    | .zero => "0"
    | .infinity => "inf"
    | .finite sig offset =>
      let n := sig * 2 ^ offset.toNat
      let d := 2 ^ (-offset).toNat
      let g := n.gcd d
      s!"{n/g}/{d/g}"
  s!"{value}:{x.negative}:{x.precision}:{x.mode}:{x.accuracy}"

def main : IO Unit := runTuple fun row => do
  let [xk,xs,xn,xe,xp,xm,yk,ys,yn,ye,yp,ym,zp,zm,alias,n,d] := row |
    throw (IO.userError "expected quotient operands, receiver and rationals")
  let x := readState xk xs xn xe xp xm
  let y := readState yk ys yn ye yp ym
  let z : State := ⟨.zero,false,zp.toNat,zm.toNat,0⟩
  let target := if alias == 1 then x else if alias == 2 then y else z
  let (panic, quotient) := quo target x y
  let error := (panic.map (fun reason => "panic:" ++ reason ++ ":")).getD ""
  let gcd := n.natAbs.gcd d.toNat
  let result := setRat z (n / Int.ofNat gcd) (d.toNat / gcd)
  return error ++ render quotient ++ "|" ++ render result
