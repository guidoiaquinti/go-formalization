import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerErrors

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let previous :: mode :: bytes := row
    | throw (IO.userError "expected fmt scanner failure input")
  let text := bytes.map Int.toNat
  let failure := match mode.toNat with
    | 0 => ScanFailure.none
    | 1 => ssError 1 text
    | 2 => ssErrorString text
    | 3 => ScanFailure.eof
    | 4 => ScanFailure.otherError
    | 5 => ScanFailure.otherValue
    | 6 => ssError 0 []
    | _ => ssError 3 [69,79,70]
  let (identity, message, escaped) := scanErrorHandler previous.toNat failure
  let digits := "0123456789abcdef".toList.toArray
  let hex := String.ofList (message.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
  return String.intercalate "," [toString identity, hex, toString escaped]
