namespace GoLean.Text.Template.Parse

structure ListNodeFields where
  nodeType : Int
  pos : Int
  tree : Int
  nodes : Option (List Nat)
  identity : Nat

abbrev ListNodeBuffer := Option (List Nat)
abbrev ListNodeWriteResult := Bool × ListNodeBuffer
abbrev ListNodeWriteChild := Nat → ListNodeBuffer → ListNodeWriteResult
abbrev ListNodeCopyChild := Nat → Except Unit Nat

/-- Go 1.27.0, src/text/template/parse/node.go:92–94.
Child tags preserve opaque interface values including nil or typed nil. -/
def listNodeAppend (node : Option ListNodeFields) (child : Nat) : Option ListNodeFields :=
  node.map fun old => {old with nodes := some (old.nodes.getD [] ++ [child])}

private def listWriteChildren (writeChild : ListNodeWriteChild) :
    List Nat → ListNodeBuffer → ListNodeWriteResult
  | [], builder => (true, builder)
  | child :: rest, builder =>
    let written := writeChild child builder
    if written.1 then listWriteChildren writeChild rest written.2 else written

/-- Go 1.27.0, src/text/template/parse/node.go:106–110.
Delegates each write without adding separators. Stops upon failure. -/
def listNodeWriteTo (node : Option ListNodeFields) (builder : ListNodeBuffer)
    (writeChild : ListNodeWriteChild) : ListNodeWriteResult :=
  match node with
  | none => (false, builder)
  | some old => listWriteChildren writeChild (old.nodes.getD []) builder

/-- Go 1.27.0, src/text/template/parse/node.go:100–104. -/
def listNodeString (node : Option ListNodeFields) (writeChild : ListNodeWriteChild) :
    Option (List Nat) :=
  let written := listNodeWriteTo node (some []) writeChild
  if written.1 then written.2 else none

/-- Go 1.27.0, src/text/template/parse/node.go:96–98. -/
def listNodeTree (node : Option ListNodeFields) : Option Int :=
  node.map ListNodeFields.tree

private def copyChildren (copyChild : ListNodeCopyChild) :
    List Nat → Option ListNodeFields → Except Unit (Option ListNodeFields)
  | [], fresh => .ok fresh
  | child :: rest, fresh => do
    let copied ← copyChild child
    copyChildren copyChild rest (listNodeAppend fresh copied)

/-- Go 1.27.0, src/text/template/parse/node.go:88–90 and 112–121.
An ok none represents a returned nil pointer. The fresh list
starts with nil Nodes and each delegated result is appended. -/
def listNodeCopyList (node : Option ListNodeFields) (copyChild : ListNodeCopyChild) :
    Except Unit (Option ListNodeFields) :=
  match node with
  | none => .ok none
  | some old =>
    copyChildren copyChild (old.nodes.getD []) (some ⟨11, old.pos, old.tree, none, old.identity + 1⟩)

inductive ListNodeCopyResult where
  | typedNil
  | node (copy : ListNodeFields)

/-- Go 1.27.0, src/text/template/parse/node.go:123–125.
Converting the nil pointer from CopyList to Node retains its dynamic type. -/
def listNodeCopy (node : Option ListNodeFields) (copyChild : ListNodeCopyChild) :
    Except Unit ListNodeCopyResult :=
  (listNodeCopyList node copyChild).map (fun copy => copy.elim .typedNil .node)

theorem listNodeCopy_spec (node : Option ListNodeFields) (copyChild : ListNodeCopyChild) :
    listNodeCopy node copyChild =
      (listNodeCopyList node copyChild).map fun
      | none => .typedNil
      | some copy => .node copy := by
  unfold listNodeCopy
  cases h : listNodeCopyList node copyChild with
  | error err => rfl
  | ok result => cases result <;> rfl

theorem listNodeCopy_nil (copyChild : ListNodeCopyChild) :
    listNodeCopy none copyChild = .ok .typedNil := rfl

theorem listNodeAppend_spec (node : Option ListNodeFields) (child : Nat) :
    listNodeAppend node child =
      match node with
      | none => none
      | some old => some ⟨old.nodeType, old.pos, old.tree, some (old.nodes.getD [] ++ [child]), old.identity⟩ := by
  cases node <;> rfl

theorem listNodeTree_spec (node : Option ListNodeFields) :
    listNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem listNodeCopyList_nil (copyChild : ListNodeCopyChild) : listNodeCopyList none copyChild = .ok none := rfl

private theorem copyChildren_spec (copyChild : ListNodeCopyChild) (nodes : List Nat) (fresh : ListNodeFields) :
    copyChildren copyChild nodes (some fresh) =
      (nodes.mapM copyChild).map fun copied =>
        some {fresh with nodes := if copied.isEmpty then fresh.nodes else some (fresh.nodes.getD [] ++ copied)} := by
  induction nodes generalizing fresh with
  | nil => rfl
  | cons child rest ih =>
    cases h : copyChild child with
    | error err => simp [copyChildren, List.mapM_cons, h, Except.map] <;> rfl
    | ok child' =>
      rw [copyChildren]
      simp only [h, bind, Except.bind, listNodeAppend, Option.map_some, ih, List.mapM_cons]
      cases hr : rest.mapM copyChild with
      | error err => rfl
      | ok copied => cases copied <;> simp [Except.map, List.append_assoc] <;> rfl

theorem listNodeCopyList_spec (old : ListNodeFields) (copyChild : ListNodeCopyChild) :
    listNodeCopyList (some old) copyChild = ((old.nodes.getD []).mapM copyChild).map fun nodes =>
      some ⟨11, old.pos, old.tree, if nodes.isEmpty then none else some nodes, old.identity + 1⟩ := by
  rw [listNodeCopyList, copyChildren_spec]
  rfl

private theorem listWriteChildren_success (children : List Nat) (initial : List Nat)
    (payload : Nat → List Nat) :
    listWriteChildren (fun child builder => (true, builder.map (· ++ payload child)))
      children (some initial) = (true, some (initial ++ children.flatMap payload)) := by
  induction children generalizing initial with
  | nil => simp [listWriteChildren]
  | cons child rest ih =>
    simp [listWriteChildren, ih, List.append_assoc]

theorem listNodeWriteTo_success (old : ListNodeFields) (initial : List Nat) (payload : Nat → List Nat) :
    listNodeWriteTo (some old) (some initial) (fun child builder => (true, builder.map (· ++ payload child))) =
      (true, some (initial ++ (old.nodes.getD []).flatMap payload)) :=
  listWriteChildren_success (old.nodes.getD []) initial payload

theorem listNodeWriteTo_nil (builder : ListNodeBuffer) (writeChild : ListNodeWriteChild) :
    listNodeWriteTo none builder writeChild = (false, builder) := rfl

theorem listNodeWriteTo_firstFailure (old : ListNodeFields) (child : Nat) (rest : List Nat)
    (shape : old.nodes.getD [] = child :: rest) (writeChild : ListNodeWriteChild)
    (initial partialBytes : ListNodeBuffer)
    (failed : writeChild child initial = (false, partialBytes)) :
    listNodeWriteTo (some old) initial writeChild = (false, partialBytes) := by
  simp [listNodeWriteTo, shape, listWriteChildren, failed]

theorem listNodeString_spec (node : Option ListNodeFields) (writeChild : ListNodeWriteChild) :
    listNodeString node writeChild =
      match listNodeWriteTo node (some []) writeChild with
      | (true, bytes) => bytes
      | (false, _) => none := by
  unfold listNodeString
  cases h : listNodeWriteTo node (some []) writeChild with
  | mk ok bytes => cases ok <;> rfl

end GoLean.Text.Template.Parse
