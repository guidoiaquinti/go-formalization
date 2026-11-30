import GoLean.Math.Big.GCD
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.GCD

def main : IO Unit := runTuple fun row => do
  let [op, a, b] := row
    | throw (IO.userError "expected operation and two signed integers")
  let result ← match op with
    | 0 => pure (gcd a b)
    | 1 => pure (lehmerGCD a b)
    | _ => throw (IO.userError "unknown GCD operation")
  return s!"{result.gcd}|{result.x}|{result.y}"
