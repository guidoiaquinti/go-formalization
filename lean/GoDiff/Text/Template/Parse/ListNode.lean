import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.ListNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def nodeWire (node : ListNodeFields) : String :=
  s!"{node.nodeType},{node.pos},{node.tree},{node.identity == 0},{node.nodes.isSome}:{byteWire (node.nodes.getD [])}"

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: slice :: added :: initialSize :: tail := row
    | throw (IO.userError "expected list node properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let args := (tail.drop initialSize.toNat).map Int.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, tree, if slice == 0 then none else some args, 0⟩
  let writeArg : ListNodeWriteChild := fun arg builder =>
    if arg == 0 || arg == 4 then (false, builder)
    else if arg == 6 then (true, builder)
    else match builder with
      | none => (false, none)
      | some old => (arg != 2, some (old ++ [arg + 64, 255]))
  let copyArg : ListNodeCopyChild := fun arg =>
    if arg == 0 || arg == 3 then .error ()
    else if arg == 7 then .ok 0
    else if arg == 4 then .ok 4
    else .ok (arg + 8)
  let (ok, final) := listNodeWriteTo node (if hasBuilder == 0 then none else some initial) writeArg
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (listNodeString node writeArg).elim "panic" byteWire
  let treeResult := (listNodeTree node).elim "panic" toString
  let copied := (listNodeCopy node copyArg).toOption.elim "panic" fun result =>
    match result with
    | .typedNil => "typed-nil"
    | .node copy => nodeWire copy
  let copiedList := (listNodeCopyList node copyArg).toOption.elim "panic" (fun result => result.elim "nil" nodeWire)
  let appended := (listNodeAppend node added.toNat).elim "panic" nodeWire
  return String.intercalate "~" [written, rendered, treeResult, copied, copiedList, appended]
