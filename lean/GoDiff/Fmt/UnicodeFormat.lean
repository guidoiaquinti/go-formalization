import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.UnicodeFormat

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [value, width, prec, flags] := row
    | throw (IO.userError "expected fmt Unicode format input")
  let bits ← wordInput 64 value
  let flag := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if flag 0 then some width else none, if flag 1 then some prec else none, flag 2, flag 3⟩
  let (text, zero) := fmtUnicode opts (flag 4) (UInt64.ofNat bits.toNat)
  let digits := "0123456789abcdef".toList.toArray
  let hex := String.ofList ((58 :: text).flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])
  return hex ++ "|" ++ toString zero
