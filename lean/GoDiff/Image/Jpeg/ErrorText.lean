import GoDiff.Math.Bits.Tuple
import GoLean.Image.Jpeg.ErrorText

open GoLean.Image.Jpeg

private def hex (data : List (BitVec 8)) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte.toNat / 16]!, digits[byte.toNat % 16]!])

def main : IO Unit := runTuple fun row => do
  let _ :: raw := row | throw (IO.userError "expected JPEG error text input")
  let message ← raw.mapM (wordInput 8)
  return s!"{hex (formatError message)}|{hex (unsupportedError message)}"
