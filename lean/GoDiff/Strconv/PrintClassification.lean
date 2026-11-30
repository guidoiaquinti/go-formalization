import GoLean.Strconv.PrintClassification
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.PrintClassification

def main : IO Unit := runTuple fun row => do
  let [rune] := row | throw (IO.userError "expected one signed rune")
  return s!"{isPrint rune} {isGraphic rune} {isInGraphicList rune}"
