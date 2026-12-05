import GoDiff.Math.Bits.Tuple
import GoLean.Sync.PoolDequeuePack

def main : IO Unit := runTuple fun row => do
  let [head, tail, word] := row | throw (IO.userError "expected head, tail and packed word")
  let packed := GoLean.Sync.poolDequeuePack (← wordInput 32 head) (← wordInput 32 tail)
  let (high, low) := GoLean.Sync.poolDequeueUnpack (← wordInput 64 word)
  return s!"{packed.toNat} {high.toNat} {low.toNat}"
