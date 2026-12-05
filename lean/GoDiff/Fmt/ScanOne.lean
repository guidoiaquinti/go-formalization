import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanOne

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let kind :: verb :: bytes := row
    | throw (IO.userError "expected fmt single-destination scan input")
  let target := match kind.toNat with
    | 0 | 1 => ScanDestination.signed8
    | 2 | 3 => .unsigned8
    | 4 | 5 => .boolean
    | 6 | 7 => .text
    | 8 | 9 => .byteSlice
    | 10 => .nonPointer
    | 11 => .unsupportedPointer
    | n => .scanner (n-12)
  match ssScanOne (bytes.map Int.toNat) verb target with
  | .ok text => return "ok," ++ hex text
  | .error text => return "err," ++ hex text
