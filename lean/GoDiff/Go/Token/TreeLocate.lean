import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.TreeLocate

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [base, size, present, shift, start, finish] := row
    | throw (IO.userError "expected tree search profile")
  let key := fileKey base size
  let query : FileKey := ⟨start, finish⟩
  let root : FileKey := ⟨shift + 10, shift + 12⟩
  let left : SearchTree := .node 2 ⟨shift + 1, shift + 4⟩ .empty .empty
  let right : SearchTree := .node 3 ⟨shift + 20, shift + 30⟩ .empty .empty
  let tree : SearchTree := if present == 1 then .node 1 root left right else .empty
  let hit := treeLocate tree query
  return s!"{key.start} {key.finish} {compareKey query root} {hit.found} {hit.parent} {hit.field}"
