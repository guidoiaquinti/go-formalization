import GoLean.Time.FormatAppend
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (s : List Nat) : String := String.intercalate "," (s.map toString)

private def wire (s : ByteAppend) : String :=
  s!"{bytes s.visible}:{bytes s.backing}:{s.shared}"

def main : IO Unit := runTuple fun row => do
  let native :: length :: value :: padding :: nanos :: format :: raw := row |
    throw (IO.userError "expected format and backing bytes")
  let back := raw.map Int.toNat
  let s : ByteAppend := ⟨back.take length.toNat, back, true⟩
  return s!"{wire (appendInteger s value padding.toNat)}|{wire (appendNanoseconds s nanos.toNat (BitVec.ofInt native.toNat format))}"
