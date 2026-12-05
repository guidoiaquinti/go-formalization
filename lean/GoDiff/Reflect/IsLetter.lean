import GoDiff.Math.Bits.Tuple
import GoLean.Reflect.IsLetter

open GoLean.Reflect.IsLetter

def main : IO Unit := runTuple fun row => do
  let [start, count] := row | throw (IO.userError "expected first rune and batch size")
  return String.ofList ((List.range count.toNat).map fun offset =>
    if isLetter (start + Int.ofNat offset) then '1' else '0')
