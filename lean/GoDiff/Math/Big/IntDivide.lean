import GoLean.Math.Big.IntDivide
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntDivide

def main : IO Unit := runTuple fun row => do
  let [x,y,mode,z,r,same,wordBits,quotientCap,remainderCap] := row | throw (IO.userError "expected integer division parameters")
  let m : Mode := match mode with
    | 0 => .nearestEven | 2 => .truncation | 4 => .floor | 5 => .ceil | _ => .unsupported
  let division := match divideNative x y m wordBits.toNat quotientCap.toNat remainderCap.toNat (same != 0) (r == 3 && z != 3) with
  | .error fault => "panic:" ++ fault
  | .ok (quotient,remainder) =>
    let q := if z == 0 then "nil" else toString (if same == 0 then quotient else remainder)
    let n := if r == 0 then "nil" else toString remainder
    q ++ ":" ++ n
  return division
