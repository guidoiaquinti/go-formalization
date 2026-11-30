import GoLean.Html.Template.CSSLexical
import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Html.Template.CSSLexical

private def encoded (input : List Nat) : String :=
  "x" ++ String.ofList (input.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let rune :: probe :: inputLen :: keywordLen :: raw := row
    | throw (IO.userError "expected rune, byte and CSS fields")
  let probe ← wordInput 8 probe
  let bytes ← raw.mapM fun b => (·.toNat) <$> wordInput 8 b
  let input := bytes.take inputLen.toNat
  let keyword := (bytes.drop inputLen.toNat).take keywordLen.toNat
  let hex := bytes.drop (inputLen.toNat + keywordLen.toNat)
  let (output, reused) := decodeCSS input
  let numeric := ((hexDecode hex).map fun word => toString word.toInt).getD "panic"
  return s!"{endsWithCSSKeyword input keyword} {isCSSNmchar rune} {encoded output} {reused} {isHex probe.toNat} {numeric} {encoded (skipCSSSpace input)} {isCSSSpace probe.toNat}"
