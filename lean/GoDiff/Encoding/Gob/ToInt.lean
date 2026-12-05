import GoDiff.Math.Bits.Tuple
import GoLean.Encoding.Gob.ToInt

def main : IO Unit := runTuple fun row => do
  let [word] := row | throw (IO.userError "expected one unsigned word")
  return toString (GoLean.Encoding.Gob.gobToInt (← wordInput 64 word))
