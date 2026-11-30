import GoLean.Time.DebugStrings
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def wire (input : Octets) := String.intercalate "," (input.map toString)

def main : IO Unit := runTuple fun row => do
  let width :: wall :: ext :: mode :: offset :: name := row | throw (IO.userError "expected time words and zone")
  let clock : ClockWords := ⟨← wordInput 64 wall, ← wordInput 64 ext⟩
  let name := name.map Int.toNat
  let tz := if mode ≤ 1 then asciiText "UTC" else name
  let t : LocalFieldsInput := ⟨clock, mode ≤ 1, none, ⟨"",offset⟩⟩
  return s!"{wire (timeDebugString width.toNat t tz)}|{wire (timeGoDebugString width.toNat t mode.toNat name)}"
