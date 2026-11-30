import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.PutObjectMembers

def main : IO Unit := runTuple fun row => do
  let [capacity, length] := row | throw (IO.userError "expected capacity and length")
  let (pooled, cleared) := GoLean.Encoding.Json.putObjectMembers capacity.toNat length.toNat
  return s!"{pooled} {cleared}"
