import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerRead

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let maximum :: length :: bytes := row
    | throw (IO.userError "expected fmt scanner read input")
  let src := (bytes.take length.toNat).map Int.toNat
  let dst := (bytes.drop length.toNat).map Int.toNat
  let (width, present) := ssWidth maximum
  let (count, message, original) := ssRead dst
  let (n, eof, updated, remaining) := stringReaderRead src dst
  return String.intercalate "|" [toString width, toString present, toString count, message,
    hex original, toString n, toString eof, hex updated, hex remaining]
