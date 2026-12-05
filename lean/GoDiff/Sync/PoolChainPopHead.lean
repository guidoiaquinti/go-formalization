import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolChainPopHead

def main : IO Unit := runTuple fun row => do
  let _ :: dequeues := row | throw (IO.userError "expected case marker")
  let pops := dequeues.map fun tag => if tag = 0 then none else some tag
  let render : Option Int → String
    | none => "empty"
    | some tag => toString tag
  let (value, removed) := GoLean.Sync.poolChainPopTail pops.reverse
  return s!"{render (GoLean.Sync.poolChainPopHead pops)} | {render value} {removed}"
