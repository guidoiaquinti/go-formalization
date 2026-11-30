import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.ValueValidity

open GoLean.Encoding.Json

private def outcome (n : Int) : ReadOutcome :=
  if n == 0 then .ok else if n == 1 then .eof else .other

def main : IO Unit := runTuple fun row => do
  let [value, next] := row | throw (IO.userError "expected two read outcomes")
  return toString (valueIsValid (outcome value) (outcome next))
