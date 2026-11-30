import GoLean.Html.Template.URLProcessing
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.URLProcessing

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let trusted :: norm :: nilBuilder :: count :: raw := row | throw (IO.userError "expected URL and builder fixture")
  let bytes ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let input := bytes.take count.toNat
  let prefixBytes := bytes.drop count.toNat
  let arg := URLArgument.mk input (trusted == 1)
  let builder := if nilBuilder == 1 then none else some prefixBytes
  let processed := match processURLOnto input (norm == 1) builder with
    | none => "panic x"
    | some (output, changed) => s!"{changed} {encode output}"
  return s!"{isSafeURL input} {encode (urlFilter arg)} {encode (urlEscaper arg)} {encode (urlNormalizer arg)} {encode (urlProcessor (norm == 1) arg)} {processed}"
