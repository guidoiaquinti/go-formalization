import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Btoi

open GoLean.Go.Types

def main : IO Unit := runTuple fun row => do
  match row with
  | [0] => return toString (btoi false)
  | [1] => return toString (btoi true)
  | _ => throw (IO.userError "expected boolean encoding 0 or 1")
