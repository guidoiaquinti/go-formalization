import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ConvertString

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let verb :: limit :: bytes := row
    | throw (IO.userError "expected fmt string conversion input")
  match ssConvertString (bytes.map Int.toNat) verb limit.toNat with
  | .ok text => return "ok," ++ hex text
  | .error message => return "err," ++ hex message
