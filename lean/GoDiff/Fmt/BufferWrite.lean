import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.BufferWrite

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def writeResult (result : List Nat × Nat × Option String) : String :=
  let (bytes, count, err) := result
  hex bytes ++ "," ++ toString count ++ "," ++ err.getD "nil"

def main : IO Unit := runTuple fun row => do
  let rune :: byte :: dstLength :: _reserve :: bytes := row
    | throw (IO.userError "expected fmt buffer input")
  let dst := (bytes.take dstLength.toNat).map Int.toNat
  let data := (bytes.drop dstLength.toNat).map Int.toNat
  return String.intercalate "|" [
    hex (bufferWrite dst data), hex (bufferWriteString dst data),
    hex (bufferWriteByte dst byte.toNat), hex (bufferWriteRune dst rune),
    writeResult (ppWrite dst data), writeResult (ppWriteString dst data)]
