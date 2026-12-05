import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Coverage.CounterMerge

open GoLean.Internal.Coverage.CounterMerge

def main : IO Unit := runTuple fun row => do
  let mode :: pending :: length :: a :: b :: words := row
    | throw (IO.userError "expected flags, dst length, addends and counters")
  let a ← wordInput 32 a
  let b ← wordInput 32 b
  let words ← words.mapM (wordInput 32)
  let (value,overflow) := saturatingAdd a b
  let (method,sticky) := mergerSaturatingAdd (pending != 0) a b
  let (dst,failed,reported,retained) := mergeCounters (mode != 0) (pending != 0)
    (words.take length.toNat) (words.drop length.toNat)
  let bytes := String.intercalate "," (dst.map (fun x => toString x.toNat))
  return s!"{value.toNat} {overflow} {method.toNat} {sticky} {failed} {reported} {retained}:{bytes}"
