import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.PipeNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def nodeWire (node : PipeFields) : String :=
  s!"{node.nodeType},{node.pos},{node.line},{node.tree},{node.assign},{node.identity == 0},{node.declarations.isSome},{node.commands.isSome}:{byteWire (node.declarations.getD [])}:{byteWire (node.commands.getD [])}"

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: line :: tree :: assign :: declSlice :: cmdSlice ::
      added :: initialSize :: declCount :: tail := row
    | throw (IO.userError "expected pipe properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let children := (tail.drop initialSize.toNat).map Int.toNat
  let decls := children.take declCount.toNat
  let cmds := children.drop declCount.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, line, tree, assign != 0,
      if declSlice == 0 then none else some decls, if cmdSlice == 0 then none else some cmds, 0⟩
  let writeDecl : PipeWriteChild := fun tag buffer =>
    if tag == 0 then (false, buffer)
    else if tag == 1 then (true, buffer)
    else match buffer with
      | none => (false, none)
      | some out => (true, some (out ++ if tag == 2 then [36, 120, 46, 102] else [36, 121]))
  let writeCmd : PipeWriteChild := fun tag buffer =>
    if tag == 0 then (false, buffer)
    else if tag == 1 || tag == 5 then (true, buffer)
    else match buffer with
      | none => (false, none)
      | some out => (tag != 3, some (out ++ [tag + 64, 255]))
  let copyDecl : PipeCopyChild := fun tag => if tag == 0 then .error () else .ok (tag + 8)
  let copyCmd : PipeCopyChild := fun tag =>
    if tag == 0 || tag == 1 then .ok tag else if tag == 4 then .error () else .ok (tag + 8)
  let (ok, final) := pipeNodeWriteTo node (if hasBuilder == 0 then none else some initial) writeDecl writeCmd
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (pipeNodeString node writeDecl writeCmd).elim "panic" byteWire
  let treeResult := (pipeNodeTree node).elim "panic" toString
  let copied := (pipeNodeCopy node copyDecl copyCmd).toOption.elim "panic" fun result =>
    match result with
    | .typedNil => "typed-nil"
    | .node copy => nodeWire copy
  let copiedPipe := (pipeNodeCopyPipe node copyDecl copyCmd).toOption.elim "panic" (fun result => result.elim "nil" nodeWire)
  let appended := (pipeNodeAppend node added.toNat).elim "panic" nodeWire
  return String.intercalate "~" [written, rendered, treeResult, copied, copiedPipe, appended]
