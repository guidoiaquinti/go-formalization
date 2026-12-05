import GoDiff.Math.Bits.Tuple
import GoLean.Text.Scanner.TokenString

def main : IO Unit := runTuple fun row => do
  let [rune] := row | throw (IO.userError "expected one scanner token")
  let digits := "0123456789abcdef".toList.toArray
  return String.ofList ((GoLean.Text.Scanner.tokenString rune).flatMap fun b =>
    [digits[b/16]!, digits[b%16]!])
