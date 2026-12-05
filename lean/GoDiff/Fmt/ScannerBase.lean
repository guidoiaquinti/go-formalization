import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerBase

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let verb :: length :: bytes := row
    | throw (IO.userError "expected fmt scanner base input")
  let data := (bytes.take length.toNat).map Int.toNat
  let allowed := (bytes.drop length.toNat).map Int.toNat
  let accepted := match ssOkVerb verb allowed [116,121,112,101] with
    | .ok ok => toString ok
    | .error msg => hex msg
  let base := match ssGetBase verb with
    | .ok (n, digits) => toString n ++ "," ++ digits
    | .error msg => hex msg
  let (digits, found, prefixBytes, eof) := ssScanBasePrefix data
  return String.intercalate "|" [accepted, base, String.intercalate ","
    ["0", digits, toString found, hex prefixBytes, toString prefixBytes.length,
     hex (data.drop prefixBytes.length), toString eof]]
