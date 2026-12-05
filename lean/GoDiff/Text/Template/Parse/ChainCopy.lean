import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ChainCopy

open GoLean.Text.Template.Parse

private def fieldList : List Int → IO (List (List Nat))
  | [] => pure []
  | size :: row => do
    let field := (row.take size.toNat).map Int.toNat
    return field :: (← fieldList (row.drop size.toNat))
termination_by row => row.length
decreasing_by simp; omega

def main : IO Unit := runTuple fun row => do
  let present :: kind :: pos :: tree :: child :: slice :: tail := row
    | throw (IO.userError "expected chain properties")
  let fields ← fieldList tail
  let node := if present == 0 then none
    else some ⟨kind, pos, tree, child, if slice == 0 then none else some fields, 0, 0⟩
  let treeResult := (chainTree node).elim "panic" toString
  let copyResult := (chainCopy node).elim "panic" fun copy =>
    let fields := copy.fields.getD []
    let wire := fields.map fun bytes =>
      toString bytes.length ++ ":" ++ String.intercalate "," (bytes.map toString)
    String.intercalate "|" (s!"{copy.nodeType},{copy.pos},{copy.tree},{copy.child},{copy.fields.isSome},{copy.identity != 0},{copy.fieldBacking != 0}" :: wire)
  return treeResult ++ "~" ++ copyResult
