import GoLean.Go.Doc.Comment.HeadingDefaultID
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc.Comment

private def parseText : Nat → List Int → IO (HeadingText × List Int)
  | 0, _ => throw (IO.userError "incomplete heading text")
  | _ + 1, 0 :: tail => pure (.empty, tail)
  | fuel + 1, tag :: size :: tail => do
    if tag == 1 || tag == 2 then
      if size < 0 || size.toNat > tail.length then
        throw (IO.userError "invalid heading text byte count")
      let bytes ← (tail.take size.toNat).mapM (wordInput 8)
      let (rest, suffix) ← parseText fuel (tail.drop size.toNat)
      return (if tag == 1 then .plain bytes rest else .italic bytes rest, suffix)
    else if tag == 3 || tag == 4 then
      let (body, remaining) ← parseText fuel (size :: tail)
      let (rest, suffix) ← parseText fuel remaining
      return (if tag == 3 then .link body rest else .docLink body rest, suffix)
    else if tag == 5 then
      let (rest, suffix) ← parseText fuel (size :: tail)
      return (.ignored rest, suffix)
    else
      throw (IO.userError "invalid heading text tag")
  | _, _ => throw (IO.userError "incomplete heading text")

def main : IO Unit := runTuple fun input => do
  let (text, rest) ← parseText input.length input
  if !rest.isEmpty then throw (IO.userError "trailing heading input")
  return String.intercalate "," ("0" :: (headingDefaultID text).map toString)
