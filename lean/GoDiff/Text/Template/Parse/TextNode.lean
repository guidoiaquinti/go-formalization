import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TextNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: hasText :: quoted :: initialSize :: tail := row
    | throw (IO.userError "expected text node properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let body := (tail.drop initialSize.toNat).map Int.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, tree, if hasText == 0 then none else some body, 0, 0⟩
  let (ok, final) := textNodeWriteTo node (if hasBuilder == 0 then none else some initial) (quoted != 0)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (textNodeString node (quoted != 0)).elim "panic" byteWire
  let treeResult := (textNodeTree node).elim "panic" toString
  let copied := (textNodeCopy node).elim "panic" fun result =>
    s!"{result.nodeType},{result.pos},{result.tree},{result.identity != 0},{result.textBacking != 0},{result.text.isSome}:{byteWire (result.text.getD [])}"
  return String.intercalate "~" [written, rendered, treeResult, copied]
