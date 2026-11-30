import GoLean.Math.Big.SqrtStorage
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.SqrtStorage

def main : IO Unit := runTuple fun row => do
  let [width,precision] := row | throw (IO.userError "expected mantissa storage precision")
  let storage := newFloat width.toNat precision.toNat
  let first := three none 1
  let second := three (some first) 2
  return s!"{storage.length}:{storage.capacity}:{storage.isNil}|{second.value}:{second.precision}:{first.token == second.token}"
