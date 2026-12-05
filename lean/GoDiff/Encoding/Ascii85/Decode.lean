import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Ascii85.Decode

open GoLean.Encoding.Ascii85

def main : IO Unit := runTuple fun row => do
  let flush :: length :: source := row
    | throw (IO.userError "expected flush, destination length and source")
  let result := decode (List.replicate length.toNat 165) (source.map Int.toNat) (flush != 0)
  return String.intercalate " " ([toString result.written, toString result.consumed,
    result.failure.elim "-" toString] ++ result.destination.map toString)
