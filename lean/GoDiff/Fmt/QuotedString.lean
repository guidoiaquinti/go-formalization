import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.QuotedString

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let limit :: retain :: bytes := row
    | throw (IO.userError "expected fmt quoted-string input")
  let (tag, result, state) :=
    ssQuotedString (bytes.map Int.toNat) (if retain != 0 then [58] else []) limit.toNat
  return String.intercalate "," [toString tag, hex result, hex state.token,
    toString (limit.toNat-state.limit), hex state.input, toString state.eof]
