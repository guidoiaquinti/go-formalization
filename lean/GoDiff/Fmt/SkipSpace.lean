import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.SkipSpace

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let limit :: flags :: raw := row
    | throw (IO.userError "expected fmt whitespace scan input")
  let bit := flags.toNat.testBit
  let data := raw.map Int.toNat
  let (failed, count, unread, eof) := ssSkipSpace data (bit 0) (bit 1) (bit 2) limit.toNat
  let (tag, consumed, remaining, stopped) := ssScanPercent data (bit 0) (bit 1) (bit 2) limit.toNat
  let digits := "0123456789abcdef".toList.toArray
  let hex := fun bytes : List Nat =>
    String.ofList (bytes.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
  let space := String.intercalate "," [toString failed, toString count, hex unread, toString eof]
  let token := if tag == 0 then "3a25" else "3a"
  let percent := String.intercalate "," [toString tag, toString consumed, hex remaining,
    toString stopped, token]
  return space ++ "|" ++ percent
