import GoLean.Strconv.Unquote
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.Unquote

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

private def literalResult (result : Option (List Nat)) : String :=
  (result.map encode).getD "syntax"

private def prefixResult (input : List Nat) (result : Option (List Nat × List Nat)) : String :=
  match result with
  | some (out, rem) => encode out ++ " " ++ encode rem
  | none => "syntax " ++ encode input

def main : IO Unit := runTuple fun row => do
  let quote :: values := row | throw (IO.userError "expected quote and input")
  let quote ← wordInput 8 quote
  let input ← values.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let charResult := match unquoteChar input quote.toNat with
    | some c => s!"{c.value} {c.multibyte} {encode c.tail}"
    | none => "syntax 0 false x"
  return String.intercalate "|" [
    charResult, literalResult (quotedPrefix input), literalResult (unquote input),
    prefixResult input (unquotePrefix input false), prefixResult input (unquotePrefix input true)
  ]
