import GoDiff.Math.Bits.Tuple
import GoLean.Fmt.ConvertFloat

open GoLean.Fmt

private def hex (data : List Nat) : String :=
  let digits := "0123456789abcdef".toList.toArray
  String.ofList (data.flatMap fun byte => [digits[byte/16]!, digits[byte%16]!])

def main : IO Unit := runTuple fun row => do
  let width :: size :: fullWord :: fullStatus :: shortWord :: shortStatus :: raw := row
    | throw (IO.userError "expected fmt float conversion input")
  let text := raw.map Int.toNat
  let mantissa := text.takeWhile (· != 112)
  let parse : FloatParseBoundary := fun bytes requestedSize =>
    if requestedSize != size.toNat then (0, 3)
    else if bytes == text then (fullWord.toNat, fullStatus.toNat)
    else if bytes == mantissa then (shortWord.toNat, shortStatus.toNat)
    else (0, 3)
  match ssConvertFloat parse width.toNat size.toNat text with
  | .ok word => return toString word
  | .error (name, status, input) => return String.intercalate "," [name, toString status, hex input]
