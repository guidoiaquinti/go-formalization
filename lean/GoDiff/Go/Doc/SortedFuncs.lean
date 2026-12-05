import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.SortedFuncs

open GoLean.Go.Doc

private def readEntry (id : Nat) (raw : List Int) : IO (Option SortedFuncEntry) := do
  if raw == [-1] then return none
  let level :: decl :: size :: bytes := raw | throw (IO.userError "truncated method")
  if size < 0 || bytes.length < size.toNat then throw (IO.userError "invalid function name length")
  let name ← (bytes.take size.toNat).mapM (wordInput 8)
  let origin ← (bytes.drop size.toNat).mapM (wordInput 8)
  return some ⟨id + 1, name.map BitVec.toNat, origin.map (UInt8.ofNat ∘ BitVec.toNat), level, decl == 1⟩

def main : IO Unit := runTuple fun row => do
  let allMethods :: tail := row | throw (IO.userError "missing method flag")
  let entries ← ((tail.splitOn (-1000)).drop 1).zipIdx.mapM fun (entry, id) => readEntry id entry
  match sortedFuncs entries (allMethods == 1) with
  | .error () => return "panic"
  | .ok (capacity, result) =>
    return s!"{capacity}:{String.intercalate "," (result.map fun entry => toString entry.identity)}"
