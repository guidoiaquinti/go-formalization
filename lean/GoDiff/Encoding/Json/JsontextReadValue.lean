import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JsontextReadValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let offset :: bytes := row | throw (IO.userError "expected an initial offset")
  let (result, next) := readJsontextValue (bytes.map Int.toNat) offset.toNat
  return match result with
    | .error err => s!"{err} {next}"
    | .ok raw => s!"ok {next} " ++ String.intercalate " " (raw.map toString)
