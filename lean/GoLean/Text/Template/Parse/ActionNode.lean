namespace GoLean.Text.Template.Parse

structure ActionTree where
  identity : Nat
  leftDelim : List Nat
  rightDelim : List Nat

structure ActionFields where
  identity : Nat
  nodeType : Int
  pos : Int
  line : Int
  tree : Option ActionTree
  pipe : Option Nat

abbrev ActionBuffer := Option (List Nat)
abbrev ActionWrite := Nat → List Nat → Bool × List Nat
abbrev ActionCopyPipe := Nat → Except Unit Nat

/-- Go 1.27.0, src/text/template/parse/node.go:285–287.
Both absence of the receiver and a nil tree are distinguished. -/
def actionTree (node : Option ActionFields) : Option (Option ActionTree) :=
  node.map ActionFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:289–291.
The nil pipeline copies to nil. A nonnil pipeline copy is delegated before
constructing the new action. The receiver of newAction may be a nil tree. -/
def actionCopy (node : Option ActionFields) (copyPipe : ActionCopyPipe) :
    Except Unit ActionFields := do
  let some old := node | .error ()
  let pipe ← old.pipe.mapM copyPipe
  return {old with identity := old.identity + 1, nodeType := 1, pipe := pipe}

/-- Go 1.27.0, src/text/template/parse/node.go:279–283.
Write the left delimiter, run the pipeline, and write the right delimiter
only after successful pipeline rendering. -/
def actionWriteTo (node : Option ActionFields) (builder : ActionBuffer) (writePipe : ActionWrite) :
    Bool × ActionBuffer :=
  match node with
  | none => (false, builder)
  | some action =>
    match action.tree, builder with
    | some tree, some initial =>
      let before := initial ++ tree.leftDelim
      match action.pipe with
      | none => (false, some before)
      | some pipe =>
        let (ok, rendered) := writePipe pipe before
        if ok then (true, some (rendered ++ tree.rightDelim)) else (false, some rendered)
    | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:273–277. -/
def actionString (node : Option ActionFields) (writePipe : ActionWrite) : Option (List Nat) :=
  let written := actionWriteTo node (some []) writePipe
  if written.1 then written.2 else none

theorem actionTree_spec (node : Option ActionFields) :
    actionTree node = match node with | none => none | some action => some action.tree := by
  cases node <;> rfl

theorem actionCopy_nilReceiver (copyPipe : ActionCopyPipe) :
    actionCopy none copyPipe = .error () := rfl

theorem actionCopy_spec (old : ActionFields) (copyPipe : ActionCopyPipe) :
    actionCopy (some old) copyPipe =
      (match old.pipe with
      | none => .ok ⟨old.identity + 1, 1, old.pos, old.line, old.tree, none⟩
      | some pipe => (copyPipe pipe).map fun copied =>
          ⟨old.identity + 1, 1, old.pos, old.line, old.tree, some copied⟩) := by
  cases h : old.pipe with
  | none => simp [actionCopy, h, Option.mapM] <;> rfl
  | some pipe =>
    cases hcopy : copyPipe pipe <;> simp [actionCopy, h, hcopy, Option.mapM] <;> rfl

theorem actionWriteTo_nilReceiver (buffer : ActionBuffer) (writePipe : ActionWrite) :
    actionWriteTo none buffer writePipe = (false, buffer) := rfl

theorem actionWriteTo_nilTree (old : ActionFields) (initial : List Nat) (writePipe : ActionWrite)
    (missing : old.tree = none) :
    actionWriteTo (some old) (some initial) writePipe = (false, some initial) := by
  simp [actionWriteTo, missing]

theorem actionWriteTo_nilBuilder (old : ActionFields) (writePipe : ActionWrite) :
    actionWriteTo (some old) none writePipe = (false, none) := by
  cases h : old.tree <;> simp [actionWriteTo, h]

theorem actionWriteTo_nilPipe (old : ActionFields) (initial : List Nat) (writePipe : ActionWrite)
    (tree : ActionTree) (treeValue : old.tree = some tree) (missing : old.pipe = none) :
    actionWriteTo (some old) (some initial) writePipe = (false, some (initial ++ tree.leftDelim)) := by
  simp [actionWriteTo, treeValue, missing]

theorem actionWriteTo_delegate (old : ActionFields) (initial : List Nat) (writePipe : ActionWrite)
    (tree : ActionTree) (pipe : Nat) (treeValue : old.tree = some tree) (pipeValue : old.pipe = some pipe)
    (ok : Bool) (rendered : List Nat)
    (delegated : writePipe pipe (initial ++ tree.leftDelim) = (ok, rendered)) :
    actionWriteTo (some old) (some initial) writePipe =
      (ok, some (rendered ++ if ok then tree.rightDelim else [])) := by
  cases ok <;> simp [actionWriteTo, treeValue, pipeValue, delegated]

theorem actionString_spec (node : Option ActionFields) (writePipe : ActionWrite) :
    actionString node writePipe =
      match actionWriteTo node (some []) writePipe with
      | (true, bytes) => bytes
      | (false, _) => none := by
  unfold actionString
  cases written : actionWriteTo node (some []) writePipe with
  | mk ok bytes => cases ok <;> rfl

end GoLean.Text.Template.Parse
