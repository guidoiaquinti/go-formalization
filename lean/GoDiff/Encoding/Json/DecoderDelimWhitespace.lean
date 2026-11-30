import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Json.DecoderDelimWhitespace

def main : IO Unit := runTuple fun row => do
  let 0 :: unread := row | throw (IO.userError "missing row marker")
  return toString (GoLean.Encoding.Json.countNextDelimWhitespace (unread.map Int.toNat))
