import GoLean.Go.Doc.LastComment
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Doc

private def spans : List Int → Except String (List CommentSpan)
  | [] => .ok []
  | start :: stop :: rest => (spans rest).map (fun groups => ⟨start, stop⟩ :: groups)
  | _ => .error "incomplete comment span"

def main : IO Unit := runTuple fun row => do
  let present :: start :: stop :: rest := row | throw (IO.userError "incomplete block")
  let groups ← IO.ofExcept (spans rest)
  let block : Option CommentSpan := if present == 0 then none else some ⟨start, stop⟩
  return toString ((lastComment block groups).map Int.ofNat |>.getD (-1))
