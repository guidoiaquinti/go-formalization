import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.Wrap

private def words : List Int → IO (List (List UInt8))
  | [] => pure []
  | length :: tail => do
    if length <= 0 || tail.length < length.toNat then throw (IO.userError "invalid word length")
    let bytes ← (tail.take length.toNat).mapM (wordInput 8)
    return bytes.map UInt8.ofBitVec :: (← words (tail.drop length.toNat))
termination_by row => row.length
decreasing_by simp; omega

def main : IO Unit := runTuple fun row => do
  let width :: input := row | throw (IO.userError "missing wrap width")
  let input ← words input
  return match GoLean.Go.Doc.Comment.wrap input width with
    | none => "panic"
    | some breaks => String.intercalate "," (breaks.map toString)
