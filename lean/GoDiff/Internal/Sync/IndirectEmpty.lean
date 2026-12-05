import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.NewIndirectNode

def main : IO Unit := runTuple fun row => do
  let [mask] := row | throw (IO.userError "expected occupation mask")
  let bits ← wordInput 16 mask
  let children := (List.range 16).map fun i => if bits.getLsbD i then some () else none
  return toString (GoLean.Internal.Sync.indirectEmpty children)
