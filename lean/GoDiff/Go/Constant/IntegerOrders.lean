import GoLean.Go.Constant.IntegerOrders
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Constant

private def renderShift : Except String IntegerValue → String
  | .error reason => "panic:" ++ reason
  | .ok .unknown => "unknown"
  | .ok (.small word) => s!"small:{word.toInt}"
  | .ok (.large n) => s!"large:{n}"
  | .ok .other => "-"

def main : IO Unit := runTuple fun row => do
  let [value, unknown, direction, count, candidate, comparison] := row |
    throw (IO.userError "expected shift and comparison observations")
  let op : ShiftOp := match direction with
    | 0 => .left
    | 1 => .right
    | _ => .other "+"
  let relation : Comparison := match comparison with
    | 0 => .eq
    | 1 => .ne
    | 2 => .lt
    | 3 => .le
    | 4 => .gt
    | 5 => .ge
    | _ => .other "+"
  let shifted := shift (if unknown == 0 then makeInt value else .unknown) op count.toNat
  let compared := match cmpZero candidate relation with
    | .ok b => toString b
    | .error reason => "panic:" ++ reason
  return renderShift shifted ++ "|" ++ compared
