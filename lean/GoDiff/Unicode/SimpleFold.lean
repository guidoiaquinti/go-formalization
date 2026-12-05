import GoDiff.Math.Bits.Tuple
import GoLean.Strings.EqualFold
import GoLean.Unicode.SimpleFold

def main : IO Unit := runTuple fun row => do
  let [r] := row | throw (IO.userError "expected one signed rune")
  let expected := if r < 0 then r else Int.ofNat (GoLean.Strings.equalFoldSuccessor r.toNat)
  return s!"{GoLean.Unicode.simpleFold r} {expected}"
