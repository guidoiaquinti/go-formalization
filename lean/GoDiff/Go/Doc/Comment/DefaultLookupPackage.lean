import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.DefaultLookupPackage

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by package-name bytes")
  let name ← raw.mapM (wordInput 8)
  return (GoLean.Go.Doc.Comment.defaultLookupPackage name).elim "miss" fun found =>
    "hit" ++ String.join (found.map fun byte => " " ++ toString byte.toNat)
