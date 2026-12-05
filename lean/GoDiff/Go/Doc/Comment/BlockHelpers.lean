import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.BlockHelpers

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun row => do
  match row with
  | 0 :: raw =>
    let bytes ← raw.mapM (fun byte => return (← wordInput 8 byte).toNat.toUInt8)
    return "bytes:" ++ String.intercalate "," ((inc bytes).map fun b => toString b.toNat)
  | [1] => return (blankBefore .other).elim "panic" toString
  | [2] => return (blankBefore (.list false false none)).elim "panic" toString
  | 3 :: before :: between :: counts =>
    let items := counts.map fun count => if count < 0 then none else some count.toNat
    return (blankBefore (.list (before != 0) (between != 0) (some items))).elim "panic" toString
  | _ => throw (IO.userError "expected increment bytes or block projection")
