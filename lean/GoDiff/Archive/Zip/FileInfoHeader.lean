import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.FileInfoHeader

open GoLean.Archive.Zip

def main : IO Unit := runTuple fun row => do
  let size :: seconds :: nanos :: year :: month :: day :: hour :: minute :: second :: mode :: name := row |
    throw (IO.userError "expected size, timestamp, mode and name bytes")
  let h := fileInfoHeader (name.map Int.toNat) (BitVec.ofInt 64 size) seconds nanos.toNat
    ⟨year, month, day, hour, minute, second⟩ (BitVec.ofInt 32 mode)
  let name := String.intercalate "," (h.name.map toString)
  return s!"{h.size64.toNat}:{h.size32.toNat}:{h.modified.seconds}:{h.modified.nanoseconds}:{h.modified.dateWord.toNat}:{h.modified.timeWord.toNat}:{h.creator.toNat}:{h.attributes.toNat}:{name}"
