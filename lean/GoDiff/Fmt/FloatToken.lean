import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.FloatToken

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let limit :: eof :: raw := row
    | throw (IO.userError "expected fmt float token input")
  let data := raw.map Int.toNat
  let state := ssFloatToken data limit.toNat (eof != 0)
  let (failed, real, imag, complex) := ssComplexTokens data limit.toNat (eof != 0)
  let snapshot := fun s : FloatTokenState =>
    [hex s.token, toString (limit.toNat-s.limit), hex s.input, toString s.eof]
  return String.intercalate "," (snapshot state) ++ "|" ++
    String.intercalate "," ([toString failed, hex real, hex imag] ++ snapshot complex)
