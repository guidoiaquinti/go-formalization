import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.IsStdPkg

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by package-name bytes")
  let name ← raw.mapM (wordInput 8)
  return if GoLean.Go.Doc.Comment.isStdPkg name then "hit" else "miss"
