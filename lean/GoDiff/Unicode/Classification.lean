import GoDiff.Math.Bits.Tuple
import GoLean.Unicode.Classification

open GoLean.Unicode.Classification

def main : IO Unit := runTuple fun row => do
  let [r] := row | throw (IO.userError "expected one signed rune")
  return s!"{isDigit r} {isLetter r} {isUpper r} {isLower r} {isTitle r} {isControl r} {isSpace r} {isMark r} {isNumber r} {isPunct r} {isSymbol r} {isGraphic r} {isPrint r}"
