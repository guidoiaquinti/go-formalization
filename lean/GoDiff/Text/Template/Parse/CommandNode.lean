import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.CommandNode

open GoLean.Text.Template.Parse

private def byteWire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def nodeWire (node : CommandFields) : String :=
  s!"{node.nodeType},{node.pos},{node.tree},{node.identity == 0},{node.args.isSome}:{byteWire (node.args.getD [])}"

def main : IO Unit := runTuple fun row => do
  let present :: hasBuilder :: kind :: pos :: tree :: slice :: added :: initialSize :: tail := row
    | throw (IO.userError "expected command properties")
  let initial := (tail.take initialSize.toNat).map Int.toNat
  let args := (tail.drop initialSize.toNat).map Int.toNat
  let node := if present == 0 then none
    else some ⟨kind, pos, tree, if slice == 0 then none else some args, 0⟩
  let isPipe := fun arg : Nat => arg == 4 || arg == 5
  let writeArg : CommandWriteArg := fun arg builder =>
    if arg == 0 || arg == 4 then (false, builder)
    else if arg == 6 then (true, builder)
    else match builder with
      | none => (false, none)
      | some old => (arg != 2, some (old ++ [arg + 64, 255]))
  let copyArg : CommandCopyArg := fun arg =>
    if arg == 0 || arg == 3 then .error ()
    else if arg == 7 then .ok 0
    else if arg == 4 then .ok 4
    else .ok (arg + 8)
  let (ok, final) := commandWriteTo node (if hasBuilder == 0 then none else some initial) isPipe writeArg
  let written := (if ok then "ok:" else "panic:") ++ final.elim "nil" byteWire
  let rendered := (commandString node isPipe writeArg).elim "panic" byteWire
  let treeResult := (commandTree node).elim "panic" toString
  let copied := (commandCopy node copyArg).toOption.elim "panic" (fun result => result.elim "typed-nil" nodeWire)
  let appended := (commandAppend node added.toNat).elim "panic" nodeWire
  return String.intercalate "~" [written, rendered, treeResult, copied, appended]
