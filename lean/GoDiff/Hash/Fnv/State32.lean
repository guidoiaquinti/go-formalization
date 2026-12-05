import GoDiff.Math.Bits.Tuple
import GoLean.Hash.Fnv.State32

open GoLean.Hash.Fnv

private def result (sum : BitVec 32 → BitVec 32)
    (write : BitVec 32 → List (BitVec 8) → BitVec 32 × Nat × Option Unit)
    (state : BitVec 32) (left right : List (BitVec 8)) : String :=
  let (middle, leftCount, leftError) := write state left
  let (final, rightCount, rightError) := write middle right
  s!"{(sum state).toNat} {(sum middle).toNat} {leftCount} {leftError.isNone} " ++
    s!"{(sum final).toNat} {rightCount} {rightError.isNone}"

def main : IO Unit := runTuple fun row => do
  let seed :: split :: payload := row | throw (IO.userError "expected accumulator, split, and bytes")
  let state ← wordInput 32 seed
  let data ← payload.mapM (wordInput 8)
  let left := data.take split.toNat
  let right := data.drop split.toNat
  return s!"{new32.toNat} {new32a.toNat} " ++
    result sum32 write32 state left right ++ " " ++ result sum32a write32a state left right
