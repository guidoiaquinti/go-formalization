import GoLean.Strconv.QuoteRune
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.QuoteRune

private def encode (bytes : List Nat) : String :=
  "x" ++ String.ofList (bytes.flatMap fun byte => (hexDigits 2 byte).map Char.ofNat)

def main : IO Unit := runTuple fun row => do
  let rune :: delimiter :: ascii :: graphic :: bytes := row
    | throw (IO.userError "expected rune, delimiter, flags, and prefix")
  let delimiter ← wordInput 8 delimiter
  let dst ← bytes.mapM fun byte => (·.toNat) <$> wordInput 8 byte
  let quote := delimiter.toNat
  return String.intercalate " " ([
    quoteRune rune, quoteRuneToASCII rune, quoteRuneToGraphic rune,
    appendQuoteRune dst rune, appendQuoteRuneToASCII dst rune, appendQuoteRuneToGraphic dst rune,
    quoteRuneWith rune quote (ascii == 1) (graphic == 1),
    appendQuotedRuneWith dst rune quote (ascii == 1) (graphic == 1),
    appendEscapedRune dst rune quote (ascii == 1) (graphic == 1)
  ].map encode)
