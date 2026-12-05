import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.TypeComparable

open GoLean.Reflect.TypeComparable

private def parse : Nat → List Int → IO (Shape × List Int)
  | 0, _ | _, [] => throw (IO.userError "incomplete comparability shape")
  | fuel + 1, 17 :: length :: rest => do
    let (element, after) ← parse fuel rest
    return (.array length.toNat element, after)
  | _, 100 :: rest => pure (.noFields, rest)
  | fuel + 1, 101 :: rest => do
    let (head, afterHead) ← parse fuel rest
    let (tail, afterTail) ← parse fuel afterHead
    return (.field head tail, afterTail)
  | _, kind :: rest => pure (.scalar kind.toNat, rest)

def main : IO Unit := runTuple fun row => do
  let (shape, rest) ← parse row.length row
  if !rest.isEmpty then throw (IO.userError "extra comparability shape tokens")
  return toString (typeComparable shape)
