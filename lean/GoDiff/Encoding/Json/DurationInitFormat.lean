import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DurationInitFormat

def main : IO Unit := runTuple fun row => do
  let base :: format := row | throw (IO.userError "missing duration base")
  let base ← wordInput 64 base
  let format ← format.mapM (wordInput 8)
  let (ok, next) := GoLean.Encoding.Json.durationInitFormat
    (UInt64.ofNat base.toNat) (format.map fun b => UInt8.ofNat b.toNat)
  return s!"{ok} {next}"
