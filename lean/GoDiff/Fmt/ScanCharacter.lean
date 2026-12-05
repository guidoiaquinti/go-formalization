import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ScanCharacter

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let width :: limit :: bytes := row
    | throw (IO.userError "expected fmt character-scan input")
  let data := bytes.map Int.toNat
  let (tag, rune, remaining, eof) := ssScanRune data width.toNat (limit > 0)
  let message := if tag == 2 then
    "overflow on character value ".toUTF8.data.toList.map UInt8.toNat ++
      GoLean.Unicode.Utf8.appendRune [] rune
    else []
  return String.intercalate "," [toString tag, toString (if tag == 0 then rune else 0), hex message,
    toString (if tag == 1 then 0 else 1), toString eof, hex remaining]
