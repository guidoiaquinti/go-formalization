import GoLean.Runtime.FloatClasses
import GoDiff.Math.Bits.Tuple

open GoLean.Runtime.FloatClasses

def main : IO Unit := runTuple fun row => do
  let [input] := row | throw (IO.userError "expected one binary64 storage word")
  let word ← wordInput 64 input
  return s!"{isNaN word}|{isFinite word}|{isInf word}"
