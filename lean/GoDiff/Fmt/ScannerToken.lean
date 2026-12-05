import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScannerToken

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

private def snapshot (result : Bool × Nat × List Nat × List Nat × Bool) : String :=
  let (failed, count, token, unread, eof) := result
  String.intercalate "," [toString failed, toString count, hex token, hex unread, toString eof]

def main : IO Unit := runTuple fun row => do
  let limit :: flags :: mode :: raw := row
    | throw (IO.userError "expected fmt token input")
  let data := raw.map Int.toNat
  let bit := flags.toNat.testBit
  let predicate : Option (Nat → Bool) := match mode.toNat with
    | 1 => some (fun r => r ≥ 48 && r ≤ 57)
    | 2 => some (fun _ => true)
    | 3 => some (fun r => r == 0xfffd)
    | _ => none
  let privateResult := ssToken data [58] limit.toNat (bit 0) (bit 1) (bit 2) (bit 3)
    (predicate.getD fun r => scanNotSpace r)
  let publicResult := ssPublicToken data limit.toNat (bit 0) (bit 1) (bit 2) (bit 3) predicate
  return snapshot privateResult ++ "|" ++ snapshot publicResult
