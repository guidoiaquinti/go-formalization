import GoDiff.Math.Bits.Tuple
import GoLean.Mime.QuotedPrintable.Helpers

open GoLean.Mime.QuotedPrintable

private def render : Except Nat Nat → String
  | .ok value => s!"ok:{value}"
  | .error byte => s!"err:{byte}"

def main : IO Unit := runTuple fun row => do
  let rune :: first :: data := row | throw (IO.userError "expected rune, byte and optional input")
  let byte ← wordInput 8 first
  let data ← data.mapM (wordInput 8)
  return s!"{isQPDiscardWhitespace rune} {isWhitespace byte} {render (fromHex byte)} {render (readHexByte data)}"
