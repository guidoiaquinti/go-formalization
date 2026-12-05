import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.StringNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: initialSize :: quotedSize :: tail := row
    | throw (IO.userError "expected string node properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let rest := tail.drop initialSize.toNat
  let quoted := (rest.take quotedSize.toNat).map Int.toNat
  let body := (rest.drop quotedSize.toNat).map Int.toNat
  let node := if present == 0 then none else some ⟨kind, pos, tree, quoted, body, 0⟩
  let (ok, final) := stringNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (stringNodeString node).elim "panic" byteWire
  let treeResult := (stringNodeTree node).elim "panic" toString
  let copied := (stringNodeCopy node).elim "panic" fun result =>
    s!"{result.nodeType},{result.pos},{result.tree},{result.identity != 0}:{byteWire result.quoted}:{byteWire result.text}"
  return String.intercalate "~" [written, rendered, treeResult, copied]
