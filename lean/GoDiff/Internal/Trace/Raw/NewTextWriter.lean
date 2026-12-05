import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Trace.Raw.NewTextWriter

open GoLean.Internal.Trace.Raw

def main : IO Unit := runTuple fun row => do
  let [n, count, failed] := row | throw (IO.userError "expected version, count, and error flag")
  let v ← wordInput 32 n
  let (stored, err) := newTextWriter v.toNat.toUInt32 fun header =>
    (count.toNat, failed != 0 || header != ("Trace Go1." ++ toString n ++ "\n"))
  return s!"{stored.map toString |>.getD "-"} {err}"
