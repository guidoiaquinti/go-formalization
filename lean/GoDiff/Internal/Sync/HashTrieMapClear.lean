import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapClear

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let initialized :: keys := row | throw (IO.userError "expected root profile")
  let previous : Option TrieRoot :=
    if initialized == 0 then none else some ⟨0, keys.map Int.toNat⟩
  let root := hashTrieMapClear previous
  let again := hashTrieMapClear (some root)
  return s!"{root.generation} {root.entries.length} {again.generation} {again.entries.length}"
