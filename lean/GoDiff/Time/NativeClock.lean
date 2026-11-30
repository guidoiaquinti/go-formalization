import GoLean.Time.NativeClock
import GoDiff.Math.Bits.Tuple

open GoLean.Time

def main : IO Unit := runTuple fun row => do
  let [mode, requested] := row | throw (IO.userError "expected observation mode and fake delay")
  if mode == 2 then
    return match interrupt false with
    | .noSignal => "none"
    | .selfSIGCHLD => "sigchld"
  let real := RealClockSample.mk 27 174 228
  let fake := if mode == 1 then some (RealClockSample.mk (946684800 + requested / 1000000000) (requested.toNat % 1000000000) 0) else none
  return if now real fake == real then "real" else "fake"
