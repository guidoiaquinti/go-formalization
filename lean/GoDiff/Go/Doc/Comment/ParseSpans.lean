import GoDiff.Math.Bits.Tuple
import GoLean.Go.Doc.Comment.ParseSpans

open GoLean.Go.Doc.Comment

private def lines : List Int → IO (List (List (BitVec 8)))
  | [] => pure []
  | len :: rest => do
    if len < 0 || rest.length < len.toNat then throw (IO.userError "invalid line length")
    let bytes ← (rest.take len.toNat).mapM (wordInput 8)
    return bytes :: (← lines (rest.drop len.toNat))
termination_by row => row.length
decreasing_by simp; omega

private def kindCode : SpanKind → Nat
  | .code => 1
  | .heading => 2
  | .list => 3
  | .oldHeading => 4
  | .paragraph => 5

def main : IO Unit := runTuple fun row => do
  let width :: row := row | throw (IO.userError "missing int width")
  let input ← lines row
  return match parseSpans width.toNat input with
    | none => "panic"
    | some spans => String.intercalate " " ("ok" :: spans.map (fun span =>
        s!"{span.start}:{span.stop}:{kindCode span.kind}"))
