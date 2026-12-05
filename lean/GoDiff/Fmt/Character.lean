import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.Character

open GoLean.Fmt

def main : IO Unit := runTuple fun row => do
  let [value, width, flags] := row
    | throw (IO.userError "expected fmt character input")
  let bits ← wordInput 64 value
  let flag := flags.toNat.testBit
  let opts : TextOptions :=
    ⟨if flag 0 then some width else none, none, flag 1, flag 2⟩
  let digits := "0123456789abcdef".toList.toArray
  let value := UInt64.ofNat bits.toNat
  let hex := fun bytes : List Nat => String.ofList (bytes.flatMap fun byte =>
    [digits[byte/16]!, digits[byte%16]!])
  return hex (fmtC opts value) ++ "|" ++ hex (fmtQc opts (flag 3) value)
