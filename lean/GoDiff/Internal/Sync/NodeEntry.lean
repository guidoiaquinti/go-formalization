import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.NodeEntry

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let [kind] := row | throw (IO.userError "expected node kind")
  let header : Option (NodeHeader Nat) :=
    if kind == 0 then none else if kind == 1 then some (.entry 1) else some (.indirect 1)
  let entryResult := match nodeEntry header with
    | .ok id => s!"entry {id}"
    | .error .nilReceiver => "nil receiver"
    | .error .wrongKind => "called entry on non-entry node"
  let indirectResult := match nodeIndirect header with
    | .ok id => s!"indirect {id}"
    | .error .nilReceiver => "nil receiver"
    | .error .wrongKind => "called indirect on entry node"
  return entryResult ++ " | " ++ indirectResult
