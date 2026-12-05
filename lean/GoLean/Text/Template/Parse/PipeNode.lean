namespace GoLean.Text.Template.Parse

structure PipeFields where
  nodeType : Int
  pos : Int
  line : Int
  tree : Int
  assign : Bool
  declarations : Option (List Nat)
  commands : Option (List Nat)
  identity : Nat

abbrev PipeBuffer := Option (List Nat)
abbrev PipeWriteResult := Bool × PipeBuffer
abbrev PipeWriteChild := Nat → PipeBuffer → PipeWriteResult
abbrev PipeCopyChild := Nat → Except Unit Nat

/-- Go 1.27.0, src/text/template/parse/node.go:202–204. -/
def pipeNodeAppend (node : Option PipeFields) (command : Nat) : Option PipeFields :=
  node.map fun old => {old with commands := some (old.commands.getD [] ++ [command])}

/-- Go 1.27.0, src/text/template/parse/node.go:234–236. -/
def pipeNodeTree (node : Option PipeFields) : Option Int :=
  node.map PipeFields.tree

private def writePipeBytes (bytes : List Nat) (buffer : PipeBuffer) : PipeWriteResult :=
  match buffer with
  | none => (false, none)
  | some out => (true, some (out ++ bytes))

private def writePipeGroup (writeChild : PipeWriteChild) (separator : List Nat) :
    List Nat → List Nat → PipeBuffer → PipeWriteResult
  | [], _, buffer => (true, buffer)
  | child :: rest, prefixBytes, buffer =>
    let spaced := if prefixBytes.isEmpty then (true, buffer) else writePipeBytes prefixBytes buffer
    if !spaced.1 then spaced else
      let written := writeChild child spaced.2
      if written.1 then writePipeGroup writeChild separator rest separator written.2 else written

private def assignmentMark (assign : Bool) : List Nat :=
  if assign then [32, 61, 32] else [32, 58, 61, 32]

/-- Go 1.27.0, src/text/template/parse/node.go:212–232.
Render declarations before the assignment marker and commands after it.
A failed delimiter write or delegated child write keeps the existing buffer. -/
def pipeNodeWriteTo (node : Option PipeFields) (buffer : PipeBuffer)
    (writeDecl writeCommand : PipeWriteChild) : PipeWriteResult :=
  match node with
  | none => (false, buffer)
  | some pipe =>
    let decls := pipe.declarations.getD []
    let rendered := writePipeGroup writeDecl [44, 32] decls [] buffer
    if !rendered.1 then rendered else
      let beforeCommands := if decls.isEmpty then rendered
        else writePipeBytes (assignmentMark pipe.assign) rendered.2
      if !beforeCommands.1 then beforeCommands else
        writePipeGroup writeCommand [32, 124, 32] (pipe.commands.getD []) [] beforeCommands.2

/-- Go 1.27.0, src/text/template/parse/node.go:206–210. -/
def pipeNodeString (node : Option PipeFields) (writeDecl writeCommand : PipeWriteChild) : Option (List Nat) :=
  let written := pipeNodeWriteTo node (some []) writeDecl writeCommand
  if written.1 then written.2 else none

private def copyPipeCommands (copyCommand : PipeCopyChild) :
    List Nat → Option PipeFields → Except Unit (Option PipeFields)
  | [], target => .ok target
  | command :: rest, target => do
    let copied ← copyCommand command
    copyPipeCommands copyCommand rest (pipeNodeAppend target copied)

/-- Go 1.27.0, src/text/template/parse/node.go:198–200 and 238–252.
Copy declarations into a nonnil slice, construct the canonical pipeline,
then append the copied commands. -/
def pipeNodeCopyPipe (node : Option PipeFields) (copyDecl copyCommand : PipeCopyChild) :
    Except Unit (Option PipeFields) :=
  match node with
  | none => .ok none
  | some old => do
    let vars ← (old.declarations.getD []).mapM copyDecl
    let fresh := some ⟨14, old.pos, old.line, old.tree, old.assign, some vars, none, old.identity + 1⟩
    copyPipeCommands copyCommand (old.commands.getD []) fresh

inductive PipeCopyResult where
  | typedNil
  | node (copy : PipeFields)

/-- Go 1.27.0, src/text/template/parse/node.go:254–256.
The nil pointer result of CopyPipe is a typed-nil Node interface. -/
def pipeNodeCopy (node : Option PipeFields) (copyDecl copyCommand : PipeCopyChild) :
    Except Unit PipeCopyResult :=
  (pipeNodeCopyPipe node copyDecl copyCommand).map (fun copy => copy.elim .typedNil .node)

theorem pipeNodeAppend_spec (node : Option PipeFields) (command : Nat) :
    pipeNodeAppend node command =
      match node with
      | none => none
      | some old =>
        some ⟨old.nodeType, old.pos, old.line, old.tree, old.assign, old.declarations,
          some (old.commands.getD [] ++ [command]), old.identity⟩ := by
  cases node <;> rfl

theorem pipeNodeTree_spec (node : Option PipeFields) :
    pipeNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem pipeNodeCopyPipe_nil (copyDecl copyCommand : PipeCopyChild) :
    pipeNodeCopyPipe none copyDecl copyCommand = .ok none := rfl

private theorem copyPipeCommands_spec (copyCommand : PipeCopyChild) (commands : List Nat) (fresh : PipeFields) :
    copyPipeCommands copyCommand commands (some fresh) =
      (commands.mapM copyCommand).map fun copied =>
        some {fresh with commands := if copied.isEmpty then fresh.commands else some (fresh.commands.getD [] ++ copied)} := by
  induction commands generalizing fresh with
  | nil => rfl
  | cons command rest ih =>
    cases h : copyCommand command with
    | error err => simp [copyPipeCommands, List.mapM_cons, h, Except.map] <;> rfl
    | ok command' =>
      rw [copyPipeCommands]
      simp only [h, bind, Except.bind, pipeNodeAppend, Option.map_some, ih, List.mapM_cons]
      cases hr : rest.mapM copyCommand with
      | error err => rfl
      | ok copied => cases copied <;> simp [Except.map, List.append_assoc] <;> rfl

theorem pipeNodeCopyPipe_spec (old : PipeFields) (copyDecl copyCommand : PipeCopyChild) :
    pipeNodeCopyPipe (some old) copyDecl copyCommand =
      ((old.declarations.getD []).mapM copyDecl).bind (fun vars =>
        ((old.commands.getD []).mapM copyCommand).map fun cmds =>
          some ⟨14, old.pos, old.line, old.tree, old.assign, some vars,
            if cmds.isEmpty then none else some cmds, old.identity + 1⟩) := by
  cases h : (old.declarations.getD []).mapM copyDecl with
  | error err => simp [pipeNodeCopyPipe, h]; rfl
  | ok vars => simp [pipeNodeCopyPipe, h, bind, Except.bind, copyPipeCommands_spec]

theorem pipeNodeCopy_spec (node : Option PipeFields) (copyDecl copyCommand : PipeCopyChild) :
    pipeNodeCopy node copyDecl copyCommand =
      (pipeNodeCopyPipe node copyDecl copyCommand).map fun
      | none => .typedNil
      | some copy => .node copy := by
  unfold pipeNodeCopy
  cases h : pipeNodeCopyPipe node copyDecl copyCommand with
  | error err => rfl
  | ok result => cases result <;> rfl

theorem pipeNodeCopy_nil (copyDecl copyCommand : PipeCopyChild) :
    pipeNodeCopy none copyDecl copyCommand = .ok .typedNil := rfl

private theorem writePipeGroup_success (children : List Nat) (initial prefixBytes separator : List Nat)
    (payload : Nat → List Nat) :
    writePipeGroup (fun child builder => (true, builder.map (· ++ payload child))) separator
      children prefixBytes (some initial) =
      (true, some (initial ++ (if children.isEmpty then [] else prefixBytes) ++
        List.intercalate separator (children.map payload))) := by
  induction children generalizing initial prefixBytes with
  | nil => simp [writePipeGroup, List.intercalate]
  | cons child rest ih =>
    have prep : (if prefixBytes.isEmpty then (true, some initial)
      else writePipeBytes prefixBytes (some initial)) = (true, some (initial ++ prefixBytes)) := by
      cases prefixBytes <;> simp [writePipeBytes]
    rw [writePipeGroup, prep]
    simp only [Bool.not_true, Bool.false_eq_true, ite_false, Option.map_some]
    rw [ih]
    cases rest <;> simp [List.intercalate, List.append_assoc]

theorem pipeNodeWriteTo_success (pipe : PipeFields) (initial : List Nat)
    (declText commandText : Nat → List Nat) :
    let vars := pipe.declarations.getD []
    let cmds := pipe.commands.getD []
    pipeNodeWriteTo (some pipe) (some initial)
      (fun child builder => (true, builder.map (· ++ declText child)))
      (fun child builder => (true, builder.map (· ++ commandText child))) =
      (true, some (initial ++ List.intercalate [44, 32] (vars.map declText) ++
        (if vars.isEmpty then [] else assignmentMark pipe.assign) ++
        List.intercalate [32, 124, 32] (cmds.map commandText))) := by
  cases h : pipe.declarations.getD [] <;>
    simp [pipeNodeWriteTo, h, writePipeGroup_success, writePipeBytes, List.intercalate]

theorem pipeNodeWriteTo_nil (buffer : PipeBuffer) (writeDecl writeCommand : PipeWriteChild) :
    pipeNodeWriteTo none buffer writeDecl writeCommand = (false, buffer) := rfl

theorem pipeNodeWriteTo_declFailure (pipe : PipeFields) (old partialBytes : PipeBuffer)
    (writeDecl writeCommand : PipeWriteChild) (first : Nat) (later : List Nat)
    (shape : pipe.declarations.getD [] = first :: later)
    (failed : writeDecl first old = (false, partialBytes)) :
    pipeNodeWriteTo (some pipe) old writeDecl writeCommand = (false, partialBytes) := by
  simp [pipeNodeWriteTo, shape, writePipeGroup, failed]

theorem pipeNodeString_spec (node : Option PipeFields) (writeDecl writeCommand : PipeWriteChild) :
    pipeNodeString node writeDecl writeCommand =
      match pipeNodeWriteTo node (some []) writeDecl writeCommand with
      | (true, bytes) => bytes
      | (false, _) => none := by
  unfold pipeNodeString
  cases h : pipeNodeWriteTo node (some []) writeDecl writeCommand with
  | mk ok bytes => cases ok <;> rfl

end GoLean.Text.Template.Parse
