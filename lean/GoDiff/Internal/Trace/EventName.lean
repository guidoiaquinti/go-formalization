import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.EventName

open GoLean.Internal.Trace.Version

def main : IO Unit := runTuple fun row => do
  let [version, event] := row | throw (IO.userError "expected version and event")
  return eventName (← wordInput 32 version) (← wordInput 8 event)
