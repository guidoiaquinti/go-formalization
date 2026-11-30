import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.JsontextWriteValue

open GoLean.Encoding.Json

def main : IO Unit := runTuple fun row => do
  let space :: raw := row | throw (IO.userError "expected spacing flag")
  let (ok, out) := writeJsontextValue (space == 1) [110, 117, 108, 108, 10] (raw.map Int.toNat)
  let status := if ok then "ok" else "syntax"
  return String.intercalate " " (status :: toString out.length :: out.map toString)
