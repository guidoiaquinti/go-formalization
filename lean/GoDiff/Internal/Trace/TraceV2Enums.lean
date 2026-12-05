import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.TraceV2Enums

open GoLean.Internal.Trace.TraceV2

def main : IO Unit := runTuple fun row => do
  let [code] := row | throw (IO.userError "expected enum code")
  let event ← wordInput 8 code
  let names := String.intercalate "," experiments
  return s!"{experimental event} {goStatusString code.toNat} {procStatusString code.toNat} {names}"
