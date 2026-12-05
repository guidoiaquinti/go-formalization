import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanInteger

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def resultText : Except ScanIntegerError Int → String
  | .ok n => toString n
  | .error .eof => "eof"
  | .error (.message bytes) => "message," ++ hex bytes
  | .error (.parse name status token) =>
    String.intercalate "," [name, toString status, hex token]

def main : IO Unit := runTuple fun row => do
  let verb :: size :: bytes := row
    | throw (IO.userError "expected fmt integer scan input")
  let data := bytes.map Int.toNat
  return resultText (ssScanInt data verb size.toNat) ++ "|" ++
    resultText (ssScanUint data verb size.toNat)
