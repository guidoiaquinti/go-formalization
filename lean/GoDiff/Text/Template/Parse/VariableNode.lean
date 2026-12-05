import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.VariableNode

open GoLean.Text.Template.Parse

private def fieldList : List Int → List (List Nat)
  | [] => []
  | size :: row => (row.take size.toNat).map Int.toNat :: fieldList (row.drop size.toNat)
termination_by row => row.length
decreasing_by simp; omega

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: slice :: initialSize :: tail := row
    | throw (IO.userError "expected variable properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let identifiers := fieldList (tail.drop initialSize.toNat)
  let node := if present == 0 then none
    else some ⟨kind, pos, tree, if slice == 0 then none else some identifiers, 0, 0⟩
  let (ok, final) := variableNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (variableNodeString node).elim "panic" byteWire
  let treeResult := (variableNodeTree node).elim "panic" toString
  let copyResult := (variableNodeCopy node).elim "panic" fun copy =>
    let wire := (copy.identifiers.getD []).map fun bytes => toString bytes.length ++ ":" ++ byteWire bytes
    String.intercalate "|" (s!"{copy.nodeType},{copy.pos},{copy.tree},{copy.identifiers.isSome},{copy.identity != 0},{copy.identifierBacking != 0}" :: wire)
  return String.intercalate "~" [written, rendered, treeResult, copyResult]
