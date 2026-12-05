import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Csv.Lexical

open GoLean.Encoding.Csv

def main : IO Unit := runTuple fun row => do
  let comma :: raw := row | throw (IO.userError "expected delimiter")
  let bytes := raw.map Int.toNat
  return s!"{validDelim comma}|{lengthNL bytes}|{nextRune bytes}|{fieldNeedsQuotes comma bytes}"
