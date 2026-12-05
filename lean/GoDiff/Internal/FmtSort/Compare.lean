import GoDiff.Math.Bits.Tuple
import GoDiff.Internal.FmtSort.KeyInput

open GoLean.Internal.FmtSort

def main : IO Unit := runTuple fun row => do
  let [kind, other, a, ax, b, bx] := row
    | throw (IO.userError "expected key kinds and values")
  if kind = 8 then
    let (direction, handled) := nilCompare (a != 0) (b != 0)
    return s!"{direction}:{handled}"
  else
    return toString (GoLean.Internal.FmtSort.compare (GoDiff.FmtSort.key kind a ax) (GoDiff.FmtSort.key other b bx))
