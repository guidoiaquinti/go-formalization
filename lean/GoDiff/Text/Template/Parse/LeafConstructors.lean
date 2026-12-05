import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.LeafConstructors

open GoLean.Text.Template.Parse

private def report (first second : LeafNodeFields Payload) (payload : Int) : String :=
  s!"{first.tree.getD 0},{first.nodeType},{first.pos},{payload},{first.identity != second.identity}"

def main : IO Unit := runTuple fun row => do
  let [kind, receiver, pos, line, value] := row |
    throw (IO.userError "expected constructor, tree token, position, line, and truth value")
  let tree := if receiver == 0 then none else some receiver
  match kind with
  | 0 =>
    let first := treeNewBool tree pos (value != 0) 0
    return report first (treeNewBool tree pos (value != 0) first.identity)
      (if first.payload then 1 else 0)
  | 1 =>
    let first := treeNewBreak tree pos line 0
    return report first (treeNewBreak tree pos line first.identity) first.payload
  | 2 =>
    let first := treeNewContinue tree pos line 0
    return report first (treeNewContinue tree pos line first.identity) first.payload
  | 3 =>
    let first := treeNewDot tree pos 0
    return report first (treeNewDot tree pos first.identity) 0
  | 4 =>
    let first := treeNewEnd tree pos 0
    return report first (treeNewEnd tree pos first.identity) 0
  | _ => throw (IO.userError s!"unexpected constructor: {kind}")
