import GoDiff.Math.Bits.Tuple
import GoLean.Compress.Flate.DeflateFast

open GoLean.Compress.Flate

def main : IO Unit := runTuple fun row => do
  let [cap, pending, count, sync, fail] := row | throw (IO.userError "expected fast step parameters")
  let r := deflateFast cap.toNat pending.toNat 1 count.toNat (sync != 0) (fail != 0)
  return s!"{r.block} {r.encode} {r.resetHistory} {r.pending} {r.tokens} {r.failed}"
