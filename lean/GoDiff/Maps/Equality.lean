import GoDiff.Math.Bits.Tuple
import GoLean.Maps.Equality

open GoLean.Maps.Equality

private def pairs : List Int → IO (List (Int × Int))
  | [] => pure []
  | k :: v :: more => return (k, v) :: (← pairs more)
  | _ => throw (IO.userError "expected key and value pairs")

private def floatEqual (a b : Int) : Bool := a != -99 && a == b

def main : IO Unit := runTuple fun row => do
  let mode :: count :: values := row | throw (IO.userError "expected mode and left size")
  let left ← pairs (values.take (2 * count.toNat))
  let right ← pairs (values.drop (2 * count.toNat))
  if mode = 0 then return toString (equal floatEqual floatEqual left right)
  let result := equalFunc floatEqual (fun a b => if mode = 2 then none else some (mode != 3 && a ≤ b))
    left right
  return result.elim "panic" toString
