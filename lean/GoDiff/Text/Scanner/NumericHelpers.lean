import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.NumericHelpers

open GoLean.Text.Scanner

def main : IO Unit := runTuple fun row => do
  let value :: bytes := row | throw (IO.userError "expected scanner numeric helper inputs")
  let r := BitVec.ofInt 32 value
  return s!"{(lower r).toInt}|{isDecimal r}|{isHex r}|{digitVal r}|{litname r}|{invalidSep (bytes.map Int.toNat)}"
