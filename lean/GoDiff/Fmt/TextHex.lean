import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.TextHex

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let width :: prec :: flags :: bytes := row
    | throw (IO.userError "expected fmt hexadecimal text input")
  let bit := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if bit 0 then some width else none, if bit 1 then some prec else none, bit 2, bit 3⟩
  let data := bytes.map Int.toNat
  let fallback := [102, 97, 108, 108, 98, 97, 99, 107]
  return String.intercalate "|" ([
    fmtSbx opts (bit 4) (bit 5) (bit 6) fallback (some data),
    fmtSbx opts (bit 4) (bit 5) (bit 6) [] (some data),
    fmtSx opts (bit 4) (bit 5) (bit 6) data,
    fmtSx { opts with precision := some 0 } (bit 4) (bit 5) (bit 6) data,
    fmtBx opts (bit 4) (bit 5) (bit 6) (some data),
    fmtBx opts (bit 4) (bit 5) (bit 6) none,
    fmtBx opts (bit 4) (bit 5) (bit 6) (some [])].map fun body => hex (58 :: body))
