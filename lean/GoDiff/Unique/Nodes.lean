import GoDiff.Math.Bits.Tuple
import GoLean.Unique.Nodes

open GoLean.Unique

def main : IO Unit := runTuple fun row => do
  let [key,hash,parent,children] := row | throw (IO.userError "expected unique node input")
  let entry := newEntryNode key hash.toNat
  let branch := newIndirectNode (parent == 1)
  let filled := { branch with occupied := children.toNat }
  return s!"{entry.key}|{entry.hash}|{entry.overflow}|{nodeEntry entry.kind}|{nodeIndirect entry.kind}|{branch.parent}|{branch.dead}|{indirectEmpty branch}|{nodeEntry branch.kind}|{nodeIndirect branch.kind}|{indirectEmpty filled}"
