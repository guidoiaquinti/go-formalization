import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.Valid

open GoLean.Encoding.Gob

def main : IO Unit := runTuple fun row => do
  let [kind, isNil] := row | throw (IO.userError "expected kind and nil observation")
  return if gobValid kind.toNat (isNil == 1) then "true" else "false"
