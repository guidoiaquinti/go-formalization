import GoDiff.Math.Bits.Tuple
import GoLean.Unicode.CaseConversion

open GoLean.Unicode.CaseConversion

def main : IO Unit := runTuple fun row => do
  let [r] := row | throw (IO.userError "expected one signed rune")
  return s!"{toUpper r} {toLower r} {toTitle r} {to 0 r} {to 1 r} {to 2 r} {to (-1) r} {to 3 r}"
