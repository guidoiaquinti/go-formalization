import GoDiff.Math.Bits.Tuple
import GoLean.Internal.Sync.HashTrieMapClear

open GoLean.Internal.Sync

def main : IO Unit := runTuple fun row => do
  let [profile] := row | throw (IO.userError "expected initialization profile")
  let previous : Option TrieRoot :=
    if profile == 0 then none else some ⟨1, if profile == 1 then [] else [7]⟩
  let run := fun applyInit =>
    let root : TrieRoot := applyInit previous
    let again : TrieRoot := applyInit (some root)
    s!"{root.generation} {root.entries.length} {again.generation} {again.entries.length}"
  return run hashTrieMapInit ++ " | " ++ run hashTrieMapInitSlow
