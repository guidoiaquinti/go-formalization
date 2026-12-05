namespace GoLean.Text.Template.Parse

/-- Node tags and positions are signed native integers. Tree tokens represent
    pointer identity independently of tree contents. -/
structure LiteralNodeFields where
  nodeType : Int
  pos : Int
  tree : Option Int

/-- Go 1.27.0, text/template/parse/node.go:437–446. Neither method
    dereferences the receiver. The pinned NodeDot enumeration value is 5. -/
def dotNodeType (_node : Option LiteralNodeFields) : Int := 5

def dotNodeString (_node : Option LiteralNodeFields) : String := "."

/-- Go 1.27.0, text/template/parse/node.go:471–480. The pinned NodeNil
    enumeration value is 12. -/
def nilNodeType (_node : Option LiteralNodeFields) : Int := 12

def nilNodeString (_node : Option LiteralNodeFields) : String := "nil"

private def writeText (builder : Option (List Nat)) (text : String) : Option (List Nat) :=
  builder.map fun initial => initial ++ text.toUTF8.data.toList.map UInt8.toNat

def dotNodeWriteTo (node : Option LiteralNodeFields) (builder : Option (List Nat)) :
    Option (List Nat) :=
  writeText builder (dotNodeString node)

def nilNodeWriteTo (node : Option LiteralNodeFields) (builder : Option (List Nat)) :
    Option (List Nat) :=
  writeText builder (nilNodeString node)

/-- The outer option denotes successful receiver access. The inner option
    denotes whether the stored tree pointer is nil. -/
def dotNodeTree (node : Option LiteralNodeFields) : Option (Option Int) :=
  node.map LiteralNodeFields.tree

def nilNodeTree (node : Option LiteralNodeFields) : Option (Option Int) :=
  node.map LiteralNodeFields.tree

/-- Go delegates to Tree.newDot or Tree.newNil, which stores the tree
    receiver without dereferencing it. The Boolean records fresh identity. -/
def dotNodeCopy (node : Option LiteralNodeFields) : Option (LiteralNodeFields × Bool) :=
  node.map fun fields => ({ fields with nodeType := 5 }, true)

def nilNodeCopy (node : Option LiteralNodeFields) : Option (LiteralNodeFields × Bool) :=
  node.map fun fields => ({ fields with nodeType := 12 }, true)

theorem dotNodeType_spec (node : Option LiteralNodeFields) :
    dotNodeType node = 5 := rfl

theorem dotNodeString_spec (node : Option LiteralNodeFields) :
    dotNodeString node = "." := rfl

theorem dotNodeWriteTo_spec (node : Option LiteralNodeFields) (builder : Option (List Nat)) :
    dotNodeWriteTo node builder =
      match builder with
      | none => none
      | some initial => some (initial ++ [46]) := by
  cases builder <;> rfl

theorem dotNodeTree_spec (node : Option LiteralNodeFields) :
    dotNodeTree node =
      match node with
      | none => none
      | some fields => some fields.tree := by
  cases node <;> rfl

theorem dotNodeCopy_spec (node : Option LiteralNodeFields) :
    dotNodeCopy node =
      match node with
      | none => none
      | some { pos, tree, .. } => some (⟨5, pos, tree⟩, true) := by
  cases node with
  | none => rfl
  | some fields => cases fields <;> rfl

theorem nilNodeType_spec (node : Option LiteralNodeFields) :
    nilNodeType node = 12 := rfl

theorem nilNodeString_spec (node : Option LiteralNodeFields) :
    nilNodeString node = "nil" := rfl

theorem nilNodeWriteTo_spec (node : Option LiteralNodeFields) (builder : Option (List Nat)) :
    nilNodeWriteTo node builder =
      match builder with
      | none => none
      | some initial => some (initial ++ [110, 105, 108]) := by
  cases builder <;> rfl

theorem nilNodeTree_spec (node : Option LiteralNodeFields) :
    nilNodeTree node =
      match node with
      | none => none
      | some fields => some fields.tree := by
  cases node <;> rfl

theorem nilNodeCopy_spec (node : Option LiteralNodeFields) :
    nilNodeCopy node =
      match node with
      | none => none
      | some { pos, tree, .. } => some (⟨12, pos, tree⟩, true) := by
  cases node with
  | none => rfl
  | some fields => cases fields <;> rfl

end GoLean.Text.Template.Parse
