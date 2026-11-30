import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ValueIndent

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let result := valueIndent (row.map fun flag => .bools (BitVec.ofInt 64 flag))
  let some opts := result.state | throw (IO.userError "missing indent options")
  return s!"{flagsGet opts.flags 2} {flagsGet opts.flags 4} {flagsGet opts.flags 32} {flagsGet opts.flags 2048}"
