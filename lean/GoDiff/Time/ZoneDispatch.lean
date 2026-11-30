import GoLean.Time.ZoneDispatch
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def octets (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def describe : ZoneRequest → String
  | .file path => s!"file|{octets path}"
  | .zip source name => s!"zip|{octets source}|{octets name}"
  | .tzdata source name => s!"tzdata|{octets source}|{octets name}"

def main : IO Unit := runTuple fun row => do
  let mode :: sourceLen :: raw := row |
    throw (IO.userError "expected operation, source length and bytes")
  let bytes := raw.map Int.toNat
  let source := bytes.take sourceLen.toNat
  let name := bytes.drop sourceLen.toNat
  return describe (if mode == 0 then loadTzinfoFromDirOrZip source name else loadTzinfo name source)
