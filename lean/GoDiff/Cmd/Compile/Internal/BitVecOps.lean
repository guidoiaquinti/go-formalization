import GoLean.Cmd.Compile.Internal.BitVecOps
import GoDiff.Math.Bits.Tuple

open GoLean.Cmd.Compile.Internal

private def wire (xs : CompileWords) : String :=
  String.intercalate "," (xs.map (toString ·.toNat))

def main : IO Unit := runTuple fun row => do
  let size :: index :: raw := row | throw (IO.userError "expected two packed compiler bit vectors")
  let count := (size.toNat + 31) / 32
  let a ← (raw.take count).mapM (wordInput 32)
  let b ← (raw.drop count).mapM (wordInput 32)
  let ix := index.toNat
  let get := if size = 0 then "-" else toString (vecGet a ix)
  let set := if size = 0 then "-" else wire (vecSet a ix)
  let unset := if size = 0 then "-" else wire (vecUnset a ix)
  return String.intercalate "|" [toString (vecEqual a b), get, set, unset,
    toString (vecEmpty a), toString (vecCount a), vecString a size.toNat, wire (vecClear a)]
