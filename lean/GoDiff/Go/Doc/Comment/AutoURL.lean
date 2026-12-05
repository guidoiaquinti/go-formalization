import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.AutoURL

def main : IO Unit := runTuple fun row => do
  let size :: input := row | throw (IO.userError "missing URL length")
  if size != input.length then throw (IO.userError "incorrect URL length")
  let input ← input.mapM (wordInput 8)
  return match GoLean.Go.Doc.Comment.autoURL input with
    | none => "miss"
    | some url => "ok:" ++ String.intercalate "," (url.map (toString ∘ BitVec.toNat))
