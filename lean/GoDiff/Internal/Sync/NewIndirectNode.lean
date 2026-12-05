import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.NewIndirectNode

def main : IO Unit := runTuple fun row => do
  let [flag] := row | throw (IO.userError "expected parent presence")
  let node := GoLean.Internal.Sync.newIndirectNode (if flag == 0 then none else some ())
  let empty := node.children.countP Option.isNone
  let value := if flag == 0 then none else some 42
  let entry := GoLean.Internal.Sync.newEntryNode flag value
  let payload := (entry.value.map toString).getD "nil"
  return s!"{node.parent.isSome} {node.isEntry} {node.dead} {node.children.length} {empty} | {entry.key} {payload} {entry.isEntry} {entry.overflow.isNone}"
