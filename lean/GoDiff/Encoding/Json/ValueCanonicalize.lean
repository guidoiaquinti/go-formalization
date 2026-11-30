import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ValueCanonicalize

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let result := valueCanonicalize (row.map fun flag => .bools (BitVec.ofInt 64 flag))
  let some opts := result.state | throw (IO.userError "missing canonicalization options")
  return s!"{flagsGet opts.flags 64} {flagsGet opts.flags 128} {flagsGet opts.flags 256}"
