import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.RuneClassification

open GoLean.Text.Template.Parse

def main : IO Unit := runTuple fun row => do
  let [r] := row | throw (IO.userError "expected one signed rune")
  return s!"{isSpace r} {isAlphaNumeric r}"
