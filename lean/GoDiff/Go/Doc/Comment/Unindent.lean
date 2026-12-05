import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.Unindent

private def decode : Nat → List Int → IO (List (List (BitVec 8)))
  | 0, _ => pure []
  | n+1, size :: rest => do
    let line ← (rest.take size.toNat).mapM (wordInput 8)
    return line :: (← decode n (rest.drop size.toNat))
  | _+1, [] => throw (IO.userError "missing line")

def main : IO Unit := runTuple fun row => do
  let count :: raw := row | throw (IO.userError "missing line count")
  let lines ← decode count.toNat raw
  let some out := GoLean.Go.Doc.Comment.unindent lines | return "nil"
  return s!"slice {out.capacity} {out.lines.length}" ++ String.join (out.lines.map fun line =>
    " " ++ toString line.length ++ String.join (line.map fun b => " " ++ toString b.toNat))
