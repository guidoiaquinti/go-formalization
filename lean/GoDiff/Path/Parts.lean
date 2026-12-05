import GoDiff.Math.Bits.Tuple
import GoLean.Path.Parts

private def hexDigits : Array Char := "0123456789abcdef".toList.toArray

private def hex (bytes : List (BitVec 8)) : String :=
  String.join (bytes.map fun byte =>
    let value := byte.toNat
    String.ofList [hexDigits[value / 16]!, hexDigits[value % 16]!])

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by path bytes")
  let bytes ← raw.mapM (wordInput 8)
  let (dir, file) := GoLean.Path.split bytes
  return String.intercalate "|" [hex dir, hex file, hex (GoLean.Path.base bytes),
    hex (GoLean.Path.ext bytes)]
