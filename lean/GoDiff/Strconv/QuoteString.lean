import GoLean.Strconv.QuoteString
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.QuoteString

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte =>
    (GoLean.Strconv.QuoteRune.hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let delimiter :: ascii :: graphic :: prefixLen :: bytes := row
    | throw (IO.userError "expected delimiter, flags, prefix length, and byte lists")
  let delimiter ← wordInput 8 delimiter
  let bytes ← bytes.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let dst := bytes.take prefixLen.toNat
  let input := bytes.drop prefixLen.toNat
  let delimiter := delimiter.toNat
  return String.intercalate " " ([
    quote input, quoteToASCII input, quoteToGraphic input,
    appendQuote dst input, appendQuoteToASCII dst input, appendQuoteToGraphic dst input,
    quoteWith input delimiter (ascii == 1) (graphic == 1),
    appendQuotedWith dst input delimiter (ascii == 1) (graphic == 1)
  ].map encode)
