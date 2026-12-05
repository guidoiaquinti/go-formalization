import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.NumericFields

open GoLean.Archive.Tar

private def field (value : FieldResult) : String :=
  s!"{value.tooLong}:{String.intercalate "," (value.bytes.map toString)}"

private def parsed (value : Option Int) : String :=
  (value.map toString).getD "error"

def main : IO Unit := runTuple fun row => do
  let bits :: width :: x :: octalLength :: payload := row
    | throw (IO.userError "expected tar numeric fields")
  let octal := (payload.take octalLength.toNat).map Int.toNat
  let binary := (payload.drop octalLength.toNat).map Int.toNat
  let formattedOctal := formatOctal bits.toNat width.toNat x
  let formattedNumeric := formatNumeric bits.toNat width.toNat x
  return s!"{field formattedOctal} | {field formattedNumeric} | {parsed (parseOctal octal)} | {parsed (parseNumeric binary)} | {parsed (parseOctal formattedOctal.bytes)} | {parsed (parseNumeric formattedNumeric.bytes)}"
