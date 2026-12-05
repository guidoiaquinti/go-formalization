import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.StatAtime

open GoLean.Archive.Tar

def main : IO Unit := runTuple fun row => do
  let [aSec, aNano, mSec, mNano, cSec, cNano] := row
    | throw (IO.userError "expected three canonical stat timestamps")
  let metadata : StatTimes := ⟨⟨aSec, aNano.toNat⟩, ⟨mSec, mNano.toNat⟩, ⟨cSec, cNano.toNat⟩⟩
  let (seconds, nanoseconds) := statAtime metadata
  return s!"{seconds} {nanoseconds}"
