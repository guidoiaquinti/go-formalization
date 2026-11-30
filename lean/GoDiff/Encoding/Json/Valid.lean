import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.Valid

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let [first, trailing] := row | throw (IO.userError "expected two read outcomes")
  let outcome (code : Int) : ReadOutcome :=
    if code == 0 then .ok else if code == 1 then .eof else .other
  return toString (valid (outcome first) (outcome trailing))
