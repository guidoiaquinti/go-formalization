import GoLean.Math.Big.WordConversion
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.WordConversion

def main : IO Unit := runTuple fun row => do
  let [width, base, leaf, words, value, outSize] := row
    | throw (IO.userError "expected word conversion fixture")
  let table := divisors width.toNat base.toNat leaf.toNat words.toNat
  let records := table.map fun r => s!"{r.value}:{r.bits}:{r.digits}"
  let bytes := convertWords value.toNat base.toNat outSize.toNat
  let output := String.ofList (bytes.map Char.ofNat)
  return s!"{String.intercalate "," records}|{output}"
