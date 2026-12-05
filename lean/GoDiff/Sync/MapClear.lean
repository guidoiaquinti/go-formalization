import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MapClear

def main : IO Unit := runTuple fun row => do
  let 0 :: keys := row | throw (IO.userError "expected map profile")
  let entries := keys.map (fun key => (key, key))
  return toString (GoLean.Sync.mapClear entries).length
