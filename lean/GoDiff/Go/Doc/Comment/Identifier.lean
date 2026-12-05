import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.Identifier

def main : IO Unit := runTuple fun row => do
  let 0 :: raw := row | throw (IO.userError "expected marker followed by identifier bytes")
  let bytes ← raw.mapM (wordInput 8)
  let (value, ok) := GoLean.Go.Doc.Comment.ident bytes
  let name := GoLean.Go.Doc.Comment.isName bytes
  return s!"{if ok then 1 else 0} {if name then 1 else 0}" ++
    String.join (value.map fun b => " " ++ toString b.toNat)
