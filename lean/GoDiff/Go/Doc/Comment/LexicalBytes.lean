import GoLean.Go.Doc.Comment.LexicalBytes
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc.Comment

def main : IO Unit := runTuple fun fields => do
  match fields with
  | [1, c] => return toString (isIdentASCII (← wordInput 8 c))
  | 0 :: leftLength :: bytes =>
    let bytes ← bytes.mapM (wordInput 8)
    if leftLength < 0 || leftLength.toNat > bytes.length then
      throw (IO.userError "invalid left length")
    let matched := commonPrefix (bytes.take leftLength.toNat) (bytes.drop leftLength.toNat)
    return String.intercalate "," ("0" :: matched.map (fun b => toString b.toNat))
  | _ => throw (IO.userError "invalid documentation lexical input")
