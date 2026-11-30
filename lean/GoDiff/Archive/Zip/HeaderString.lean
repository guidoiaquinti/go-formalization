import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.HeaderString

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let legacy :: wide :: creator :: attrs :: year :: month :: day :: hour :: minute :: second :: name := row |
    throw (IO.userError "expected header metadata, UTC civil clock and name bytes")
  let output := headerFileInfoString (name.map Int.toNat) (BitVec.ofInt 32 legacy)
    (BitVec.ofInt 64 wide) (BitVec.ofInt 16 creator) (BitVec.ofInt 32 attrs)
    ⟨year, month, day, hour, minute, second⟩
  return String.intercalate "," (output.map toString)
