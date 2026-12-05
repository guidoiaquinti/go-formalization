namespace GoLean.Text.Template.Parse

/-- A tree token tracks pointer identity, independently of delimiter bytes. -/
structure ControlNodeTree where
  identity : Int
  leftDelim : List UInt8
  rightDelim : List UInt8

structure ControlNodeFields where
  nodeType : Int
  pos : Int
  line : Int
  tree : Option ControlNodeTree

private def controlText (node : Option ControlNodeFields) (keyword : List UInt8) :
    Option (List UInt8) := do
  let fields ← node
  let tree ← fields.tree
  return tree.leftDelim ++ keyword ++ tree.rightDelim

private def writeControlText (builder : Option (List UInt8)) (text : Option (List UInt8)) :
    Option (List UInt8) :=
  text.bind fun suffix => builder.map fun content => content ++ suffix

/-- The outer option denotes successful receiver access. The inner option
    denotes whether the stored tree pointer is nil. -/
private def controlTree (node : Option ControlNodeFields) : Option (Option Int) :=
  node.map fun fields => fields.tree.map ControlNodeTree.identity

/-- The Tree constructors retain the tree pointer without dereferencing it.
    The Boolean projects a distinct allocated node identity. -/
private def copyControl (node : Option ControlNodeFields) (canonical : Int) :
    Option (ControlNodeFields × Bool) :=
  node.map fun fields => ({ fields with nodeType := canonical }, true)

/-- Go 1.27.0, text/template/parse/node.go:931–934. -/
def breakNodeString (node : Option ControlNodeFields) : Option (List UInt8) :=
  controlText node [98, 114, 101, 97, 107]

def breakNodeWriteTo (node : Option ControlNodeFields) (builder : Option (List UInt8)) :
    Option (List UInt8) :=
  writeControlText builder (breakNodeString node)

def breakNodeTree (node : Option ControlNodeFields) : Option (Option Int) :=
  controlTree node

def breakNodeCopy (node : Option ControlNodeFields) : Option (ControlNodeFields × Bool) :=
  copyControl node 21

theorem breakNodeString_spec (node : Option ControlNodeFields) :
    breakNodeString node =
      match node with
      | some { tree := some tree, .. } =>
        some (tree.leftDelim ++ [98, 114, 101, 97, 107] ++ tree.rightDelim)
      | _ => none := by
  cases node with
  | none => rfl
  | some fields => cases fields with
    | mk _ _ _ tree => cases tree <;> rfl

theorem breakNodeWriteTo_spec (node : Option ControlNodeFields) (builder : Option (List UInt8)) :
    breakNodeWriteTo node builder =
      match node, builder with
      | some { tree := some tree, .. }, some content =>
        some (content ++ tree.leftDelim ++ [98, 114, 101, 97, 107] ++ tree.rightDelim)
      | _, _ => none := by
  cases node with
  | none => cases builder <;> rfl
  | some fields => cases fields with
    | mk _ _ _ tree =>
      cases tree <;> cases builder <;>
        simp [breakNodeWriteTo, breakNodeString, writeControlText, controlText, List.append_assoc]

theorem breakNodeTree_spec (node : Option ControlNodeFields) :
    breakNodeTree node =
      match node with
      | none => none
      | some fields => some (fields.tree.map ControlNodeTree.identity) := by
  cases node <;> rfl

theorem breakNodeCopy_spec (node : Option ControlNodeFields) :
    breakNodeCopy node =
      match node with
      | none => none
      | some { pos, line, tree, .. } => some (⟨21, pos, line, tree⟩, true) := by
  cases node with
  | none => rfl
  | some fields => cases fields <;> rfl

/-- Go 1.27.0, text/template/parse/node.go:948–951. -/
def continueNodeString (node : Option ControlNodeFields) : Option (List UInt8) :=
  controlText node [99, 111, 110, 116, 105, 110, 117, 101]

def continueNodeWriteTo (node : Option ControlNodeFields) (builder : Option (List UInt8)) :
    Option (List UInt8) :=
  writeControlText builder (continueNodeString node)

def continueNodeTree (node : Option ControlNodeFields) : Option (Option Int) :=
  controlTree node

def continueNodeCopy (node : Option ControlNodeFields) : Option (ControlNodeFields × Bool) :=
  copyControl node 22

theorem continueNodeString_spec (node : Option ControlNodeFields) :
    continueNodeString node =
      match node with
      | some { tree := some tree, .. } =>
        some (tree.leftDelim ++ [99, 111, 110, 116, 105, 110, 117, 101] ++ tree.rightDelim)
      | _ => none := by
  cases node with
  | none => rfl
  | some fields => cases fields with
    | mk _ _ _ tree => cases tree <;> rfl

theorem continueNodeWriteTo_spec (node : Option ControlNodeFields) (builder : Option (List UInt8)) :
    continueNodeWriteTo node builder =
      match node, builder with
      | some { tree := some tree, .. }, some content =>
        some (content ++ tree.leftDelim ++ [99, 111, 110, 116, 105, 110, 117, 101] ++ tree.rightDelim)
      | _, _ => none := by
  cases node with
  | none => cases builder <;> rfl
  | some fields => cases fields with
    | mk _ _ _ tree =>
      cases tree <;> cases builder <;>
        simp [continueNodeWriteTo, continueNodeString, writeControlText, controlText, List.append_assoc]

theorem continueNodeTree_spec (node : Option ControlNodeFields) :
    continueNodeTree node =
      match node with
      | none => none
      | some fields => some (fields.tree.map ControlNodeTree.identity) := by
  cases node <;> rfl

theorem continueNodeCopy_spec (node : Option ControlNodeFields) :
    continueNodeCopy node =
      match node with
      | none => none
      | some { pos, line, tree, .. } => some (⟨22, pos, line, tree⟩, true) := by
  cases node with
  | none => rfl
  | some fields => cases fields <;> rfl

end GoLean.Text.Template.Parse
