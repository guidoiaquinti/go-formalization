import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.IdentifierNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def nodeWire (node : Option IdentifierFields) : String :=
  node.elim "panic" fun value =>
    s!"{value.nodeType},{value.pos},{value.tree},{value.identity == 0}:{byteWire value.ident}"

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: newPos :: newTree :: initialSize :: tail := row
    | throw (IO.userError "expected identifier properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let ident := (tail.drop initialSize.toNat).map Int.toNat
  let node := if present == 0 then none else some ⟨kind, pos, tree, ident, 0⟩
  let (ok, final) := identifierNodeWriteTo node (if hasBuilder == 0 then none else some initial)
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (identifierNodeString node).elim "panic" byteWire
  let treeResult := (identifierNodeTree node).elim "panic" toString
  let copied := nodeWire (identifierNodeCopy node)
  let positioned := nodeWire (identifierNodeSetPos node newPos)
  let attached := nodeWire (identifierNodeSetTree node newTree)
  let constructed := nodeWire (some (newIdentifier ident 1))
  return String.intercalate "~" [written, rendered, treeResult, copied, positioned, attached, constructed]
