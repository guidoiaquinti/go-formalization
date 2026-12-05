import GoDiff.Math.Bits.Tuple
import GoLean.Image.Draw.Helpers

open GoLean.Image
open GoLean.Image.Draw

private def rectangle (x y a b : Int) : Rectangle := ⟨pt x y, pt a b⟩
private def showPoint (p : Point) : String := s!"{p.x},{p.y}"
private def showRect (r : Rectangle) : String := s!"{showPoint r.lower},{showPoint r.upper}"

def main : IO Unit := runTuple fun row => do
  match row with
  | [0, value] => return toString (clamp value)
  | [1, x, y] => return toString (sqDiff (BitVec.ofInt 32 x) (BitVec.ofInt 32 y)).toNat
  | [2, width, mode, x, y, a, b, sx, sy] =>
    let identity := if mode = 0 then ImageEquality.distinct
      else if mode = 1 then ImageEquality.equal else ImageEquality.incomparable
    return match processBackward width.toNat identity (rectangle x y a b) (pt sx sy) with
      | .error problem => problem
      | .ok value => if value then "true" else "false"
  | [3, width, mode, x, y, a, b, dx, dy, da, db, ux, uy, ua, ub, sx, sy, mx, my, ma, mb, ox, oy] =>
    let mask := if mode = 2 then some (rectangle mx my ma mb) else none
    let origin := if mode = 0 then none else some (pt ox oy)
    let (result, sp, mp) := clip width.toNat (rectangle x y a b)
      (rectangle dx dy da db) (rectangle ux uy ua ub) (pt sx sy) mask origin
    return s!"{showRect result} {showPoint sp} {(mp.map showPoint).getD "-"}"
  | _ => throw (IO.userError "invalid draw helper profile")
