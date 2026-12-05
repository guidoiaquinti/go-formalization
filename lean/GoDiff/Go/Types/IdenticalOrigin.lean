import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.IdenticalOrigin

open GoLean.Go.Types.IdenticalOrigin

private def named (object origin : Int) : Named :=
  if origin < 0 then .declared object.toNat else .instantiated object.toNat origin.toNat

def main : IO Unit := runTuple fun row => do
  let [x, xOrigin, y, yOrigin] := row |
    throw (IO.userError "incomplete named type pair")
  return toString (identicalOrigin (named x xOrigin) (named y yOrigin))
