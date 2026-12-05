import GoDiff.Math.Bits.Tuple
import GoLean.Go.Token.NewFileSet

open GoLean.Go.Token

def main : IO Unit := runTuple fun row => do
  let [constructor, base, populated] := row | throw (IO.userError "expected file-set view")
  if constructor == 1 then
    return s!"{fileSetBase newFileSet} {newFileSet.files.isEmpty} {newFileSet.last.isNone}"
  let state : FileSetView :=
    if populated == 1 then ⟨base, [1], some 1⟩ else ⟨base, [], none⟩
  return toString (fileSetBase state)
