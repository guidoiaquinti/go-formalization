import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Ascii85.Encode

open GoLean.Encoding.Ascii85

def main : IO Unit := runTuple fun row => do
  let width :: n :: offset :: source := row
    | throw (IO.userError "expected int width, length, error offset and source")
  let source := source.map Int.toNat
  let (bytes,count) := encode (List.replicate ((source.length+3)/4*5+3) 165) source
  let output := String.intercalate " " (bytes.map toString)
  return s!"{(maxEncodedLen (BitVec.ofInt width.toNat n)).toInt} {count} {output} / {corruptInputError (BitVec.ofInt 64 offset)}"
