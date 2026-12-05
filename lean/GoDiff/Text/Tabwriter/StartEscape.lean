import GoDiff.Math.Bits.Tuple
import GoLean.Text.Tabwriter.StartEscape

open GoLean.Text.Tabwriter

def main : IO Unit := runTuple fun row => do
  let [previous, opener] := row | throw (IO.userError "expected previous byte and opener")
  let previous ← wordInput 8 previous
  let opener ← wordInput 8 opener
  return toString (startEscape previous.toNat.toUInt8 opener.toNat.toUInt8)
