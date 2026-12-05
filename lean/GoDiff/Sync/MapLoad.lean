import GoDiff.Math.Bits.Tuple
import GoLean.Sync.MapLoad

def main : IO Unit := runTuple fun row => do
  let key :: keys := row | throw (IO.userError "expected query key")
  let entries := keys.map (fun stored => (stored, stored))
  match GoLean.Sync.mapLoad key entries with
  | none => return "missing"
  | some value => return s!"present {value}"
