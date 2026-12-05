import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ActionNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let present :: hasTree :: hasPipe :: hasBuilder :: writeFails :: copyFails ::
      nodeType :: pos :: line :: initialSize :: leftSize :: rightSize :: raw := row
    | throw (IO.userError "expected action rendering and copy profile")
  let bytes := raw.map Int.toNat
  let initial := bytes.take initialSize.toNat
  let afterInitial := bytes.drop initialSize.toNat
  let left := afterInitial.take leftSize.toNat
  let afterLeft := afterInitial.drop leftSize.toNat
  let right := afterLeft.take rightSize.toNat
  let payload := afterLeft.drop rightSize.toNat
  let tree := if hasTree == 0 then none else some ⟨1, left, right⟩
  let pipe := if hasPipe == 0 then none else some 1
  let node := if present == 0 then none else some ⟨0, nodeType, pos, line, tree, pipe⟩
  let writePipe : ActionWrite := fun _ before => (writeFails == 0, before ++ payload)
  let copyPipe : ActionCopyPipe := fun id => if copyFails == 0 then .ok (id + 1) else .error ()
  let (ok, final) := actionWriteTo node (if hasBuilder == 0 then none else some initial) writePipe
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (actionString node writePipe).elim "panic" byteWire
  let treeResult := (actionTree node).elim "panic" (fun found => toString (found.map ActionTree.identity |>.getD 0))
  let copied := (actionCopy node copyPipe).toOption.elim "panic" fun action =>
    s!"{action.nodeType},{action.pos},{action.line},{action.tree.map ActionTree.identity |>.getD 0},{action.pipe.getD 0},{action.identity != 0}"
  return String.intercalate "~" [written, rendered, treeResult, copied]
