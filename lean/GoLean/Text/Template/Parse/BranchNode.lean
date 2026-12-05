namespace GoLean.Text.Template.Parse

inductive BranchKind where
  | ifNode
  | rangeNode
  | withNode

def branchKindTag : BranchKind → Int
  | .ifNode => 10
  | .rangeNode => 15
  | .withNode => 19

private def branchKind (nodeType : Int) : Option BranchKind :=
  if nodeType == 10 then some .ifNode
  else if nodeType == 15 then some .rangeNode
  else if nodeType == 19 then some .withNode else none

private def branchKeyword : BranchKind → List Nat
  | .ifNode => [105, 102]
  | .rangeNode => [114, 97, 110, 103, 101]
  | .withNode => [119, 105, 116, 104]

structure BranchTree where
  identity : Nat
  leftDelim : List Nat
  rightDelim : List Nat

structure BranchFields where
  nodeType : Int
  pos : Int
  line : Int
  tree : Option BranchTree
  pipe : Option Nat
  body : Option Nat
  elseBody : Option Nat
  identity : Nat

abbrev BranchBuffer := Option (List Nat)
abbrev BranchWriteResult := Bool × BranchBuffer
abbrev BranchWriteChild := Option Nat → BranchBuffer → BranchWriteResult

inductive BranchCopy where
  | node (kind : BranchKind) (copy : BranchFields)

/-- Go 1.27.0, src/text/template/parse/node.go:893–904.
Dispatch to a fresh concrete branch wrapper and retain the child pointers. -/
def branchNodeCopy (node : Option BranchFields) : Option BranchCopy := do
  let old ← node
  let kind ← branchKind old.nodeType
  return .node kind {old with nodeType := branchKindTag kind, identity := old.identity + 1}

/-- Go 1.27.0, src/text/template/parse/node.go:889–891. -/
def branchNodeTree (node : Option BranchFields) : Option (Option BranchTree) :=
  node.map BranchFields.tree

private inductive BranchWrite where
  | bytes (bytes : List Nat)
  | pipe (id : Option Nat)
  | list (id : Option Nat)

private def branchRun (writePipe writeList : BranchWriteChild) :
    List BranchWrite → BranchBuffer → BranchWriteResult
  | [], buffer => (true, buffer)
  | action :: rest, buffer =>
    let written := match action with
      | .bytes bytes => (buffer.isSome, buffer.map (· ++ bytes))
      | .pipe id => writePipe id buffer
      | .list id => writeList id buffer
    if written.1 then branchRun writePipe writeList rest written.2 else written

private def branchWords (tree : BranchTree) (kind : BranchKind) (branch : BranchFields) :
    List BranchWrite :=
  [.bytes tree.leftDelim, .bytes (branchKeyword kind), .bytes [32],
    .pipe branch.pipe, .bytes tree.rightDelim, .list branch.body] ++
    (match branch.elseBody with
    | none => []
    | some body => [.bytes tree.leftDelim, .bytes [101, 108, 115, 101], .bytes tree.rightDelim, .list (some body)]) ++
    [.bytes tree.leftDelim, .bytes [101, 110, 100], .bytes tree.rightDelim]

/-- Go 1.27.0, src/text/template/parse/node.go:860–887.
Validate the branch tag before accessing delimiters. Execute child writes
in source order, preserving successful writes when a child fails. -/
def branchNodeWriteTo (node : Option BranchFields) (buffer : BranchBuffer)
    (writePipe writeList : BranchWriteChild) : BranchWriteResult :=
  match node with
  | none => (false, buffer)
  | some branch =>
    match branchKind branch.nodeType, branch.tree with
    | some kind, some tree => branchRun writePipe writeList (branchWords tree kind branch) buffer
    | _, _ => (false, buffer)

/-- Go 1.27.0, src/text/template/parse/node.go:854–858. -/
def branchNodeString (node : Option BranchFields) (writePipe writeList : BranchWriteChild) :
    Option (List Nat) :=
  let written := branchNodeWriteTo node (some []) writePipe writeList
  if written.1 then written.2 else none

private theorem branchKind_tag (kind : BranchKind) : branchKind (branchKindTag kind) = some kind := by
  cases kind <;> rfl

theorem branchNodeCopy_spec (old : BranchFields) (kind : BranchKind)
    (tag : old.nodeType = branchKindTag kind) :
    branchNodeCopy (some old) =
      some (.node kind ⟨old.nodeType, old.pos, old.line, old.tree, old.pipe,
        old.body, old.elseBody, old.identity + 1⟩) := by
  simp [branchNodeCopy, tag, branchKind_tag]

theorem branchNodeCopy_invalid (old : BranchFields) (tag : branchKind old.nodeType = none) :
    branchNodeCopy (some old) = none := by simp [branchNodeCopy, tag]

theorem branchNodeCopy_nil : branchNodeCopy none = none := rfl

theorem branchNodeTree_spec (node : Option BranchFields) :
    branchNodeTree node =
      match node with | none => none | some branch => some branch.tree := by
  cases node <;> rfl

theorem branchNodeWriteTo_success (old : BranchFields) (kind : BranchKind) (tree : BranchTree)
    (tag : old.nodeType = branchKindTag kind) (knownTree : old.tree = some tree)
    (initial : List Nat) (pipeBody listBody : Option Nat → List Nat) :
    branchNodeWriteTo (some old) (some initial)
      (fun child builder => (true, builder.map (· ++ pipeBody child)))
      (fun child builder => (true, builder.map (· ++ listBody child))) =
      (true, some (initial ++ tree.leftDelim ++ branchKeyword kind ++ [32] ++
        pipeBody old.pipe ++ tree.rightDelim ++ listBody old.body ++
        (match old.elseBody with
        | none => []
        | some body => tree.leftDelim ++ [101, 108, 115, 101] ++ tree.rightDelim ++ listBody (some body)) ++
        tree.leftDelim ++ [101, 110, 100] ++ tree.rightDelim)) := by
  cases h : old.elseBody <;>
    simp [branchNodeWriteTo, tag, branchKind_tag, knownTree, branchWords, branchRun, h,
      List.append_assoc]

theorem branchNodeWriteTo_pipeFailure (old : BranchFields) (kind : BranchKind) (tree : BranchTree)
    (tag : old.nodeType = branchKindTag kind) (knownTree : old.tree = some tree)
    (initial partialBytes : List Nat) (writePipe writeList : BranchWriteChild)
    (failed : writePipe old.pipe (some (initial ++ tree.leftDelim ++ branchKeyword kind ++ [32])) =
      (false, some partialBytes)) :
    branchNodeWriteTo (some old) (some initial) writePipe writeList = (false, some partialBytes) := by
  simp only [List.append_assoc] at failed
  simp [branchNodeWriteTo, tag, branchKind_tag, knownTree, branchWords, branchRun, failed]

theorem branchNodeWriteTo_invalid (old : BranchFields) (buffer : BranchBuffer)
    (writePipe writeList : BranchWriteChild) (tag : branchKind old.nodeType = none) :
    branchNodeWriteTo (some old) buffer writePipe writeList = (false, buffer) := by
  simp [branchNodeWriteTo, tag]

theorem branchNodeString_spec (node : Option BranchFields) (writePipe writeList : BranchWriteChild) :
    branchNodeString node writePipe writeList =
      match branchNodeWriteTo node (some []) writePipe writeList with
      | (true, bytes) => bytes
      | (false, _) => none := by
  unfold branchNodeString
  cases h : branchNodeWriteTo node (some []) writePipe writeList with
  | mk ok bytes => cases ok <;> rfl

end GoLean.Text.Template.Parse
