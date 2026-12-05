import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanBool

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let verb :: bytes := row
    | throw (IO.userError "expected fmt boolean-scan input")
  let (tag, value, count, token, remaining, eof) := ssScanBool (bytes.map Int.toNat) verb
  return String.intercalate "," [toString tag, toString value, toString count,
    hex token, hex remaining, toString eof]
