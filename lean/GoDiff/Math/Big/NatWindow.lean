import GoLean.Math.Big.NatWindow
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatWindow

def main : IO Unit := runTuple fun row => do
  let [xi,xo,xl,xc,yi,yo,yl,yc] := row | throw (IO.userError "expected two natural slice windows")
  let x : Window := ⟨xi.toNat,xo.toNat,xl.toNat,xc.toNat⟩
  let y : Window := ⟨yi.toNat,yo.toNat,yl.toNat,yc.toNat⟩
  return s!"{alias x y}:{same x y}"
