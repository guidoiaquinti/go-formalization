import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TemplateNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: line :: tree :: pipe :: initialSize :: leftSize :: rightSize :: rest := row
    | throw (IO.userError "expected template node properties")
  let initial := (rest.take initialSize.toNat).map Int.toNat
  let afterInitial := rest.drop initialSize.toNat
  let left := (afterInitial.take leftSize.toNat).map Int.toNat
  let afterLeft := afterInitial.drop leftSize.toNat
  let right := (afterLeft.take rightSize.toNat).map Int.toNat
  let name := (afterLeft.drop rightSize.toNat).map Int.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, line, if tree == 0 then none else some ⟨tree.toNat, left, right⟩,
      name, if pipe == 0 then none else some pipe.toNat, 0⟩
  let writePipe : TemplateWrite := fun tag initial =>
    if tag == 1 then (true, initial) else (tag != 3, initial ++ [tag + 64, 255])
  let copyPipe : TemplateCopyPipe := fun tag => if tag == 4 then .error () else .ok (tag + 8)
  let (ok, final) := templateNodeWriteTo node (if hasBuilder == 0 then none else some initial) writePipe
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (templateNodeString node writePipe).elim "panic" byteWire
  let treeResult := (templateNodeTree node).elim "panic" (fun found => toString (found.map TemplateNodeTree.identity |>.getD 0))
  let copied := (templateNodeCopy node copyPipe).toOption.elim "panic" fun result =>
    s!"{result.nodeType},{result.pos},{result.line},{result.tree.map TemplateNodeTree.identity |>.getD 0},{result.pipe.getD 0},{result.identity != 0}:{byteWire result.name}"
  return String.intercalate "~" [written, rendered, treeResult, copied]
