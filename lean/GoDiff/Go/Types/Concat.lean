import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.Concat

open GoLean.Go.Types.Concat

def main : IO Unit := runTuple fun row => do
  let storage :: value :: cells := row | throw (IO.userError "incomplete concat profile")
  let input : SliceView := ⟨storage.toNat, cells⟩
  let output := concat input value
  let relation := if output.storage == input.storage then "shared:" else "separate:"
  return relation ++ String.intercalate "," (output.values.map toString)
