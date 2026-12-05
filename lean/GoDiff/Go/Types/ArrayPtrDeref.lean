import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.ArrayPtrDeref

open GoLean.Go.Types.ArrayPtrDeref

def main : IO Unit := runTuple fun row => do
  let [original, pointer, array] := row | throw (IO.userError "incomplete array pointer profile")
  let resolved : Resolved :=
    if pointer == 0 then .nonpointer
    else .pointer (if array == 0 then none else some array.toNat)
  return toString (arrayPtrDeref original.toNat resolved)
