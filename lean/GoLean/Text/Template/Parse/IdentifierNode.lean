namespace GoLean.Text.Template.Parse

structure IdentifierFields where
  nodeType : Int
  pos : Int
  tree : Int
  ident : List Nat
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:361–364.
The result retains the same receiver identity after setting Pos. -/
def identifierNodeSetPos (node : Option IdentifierFields) (pos : Int) : Option IdentifierFields :=
  node.map fun old => {old with pos := pos}

/-- Go 1.27.0, src/text/template/parse/node.go:369–372.
Tree tag zero stands for a nil tree. -/
def identifierNodeSetTree (node : Option IdentifierFields) (tree : Int) : Option IdentifierFields :=
  node.map fun old => {old with tree := tree}

/-- Go 1.27.0, src/text/template/parse/node.go:374–376. -/
def identifierNodeString (node : Option IdentifierFields) : Option (List Nat) :=
  node.map IdentifierFields.ident

/-- Go 1.27.0, src/text/template/parse/node.go:378–380.
Evaluate String before writing even when its byte sequence is empty. -/
def identifierNodeWriteTo (node : Option IdentifierFields) (builder : Option (List Nat)) :
    Bool × Option (List Nat) :=
  match identifierNodeString node, builder with
  | some text, some initial => (true, some (initial ++ text))
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:382–384. -/
def identifierNodeTree (node : Option IdentifierFields) : Option Int :=
  node.map IdentifierFields.tree

/-- The caller supplies the identity of the freshly allocated node. -/
def newIdentifier (ident : List Nat) (freshIdentity : Nat) : IdentifierFields :=
  ⟨9, 0, 0, ident, freshIdentity⟩

theorem newIdentifier_spec (ident : List Nat) (freshIdentity : Nat) :
    newIdentifier ident freshIdentity = ⟨9, 0, 0, ident, freshIdentity⟩ := rfl

/-- Go 1.27.0, src/text/template/parse/node.go:354–356 and 386–388.
Construct a canonical identifier and apply the tree and position setters. -/
def identifierNodeCopy (node : Option IdentifierFields) : Option IdentifierFields :=
  node.bind fun old =>
    let fresh := some (newIdentifier old.ident (old.identity + 1))
    identifierNodeSetPos (identifierNodeSetTree fresh old.tree) old.pos

theorem identifierNodeSetPos_spec (node : Option IdentifierFields) (pos : Int) :
    identifierNodeSetPos node pos =
      match node with
      | none => none
      | some old => some ⟨old.nodeType, pos, old.tree, old.ident, old.identity⟩ := by
  cases node <;> rfl

theorem identifierNodeSetTree_spec (node : Option IdentifierFields) (tree : Int) :
    identifierNodeSetTree node tree =
      match node with
      | none => none
      | some old => some ⟨old.nodeType, old.pos, tree, old.ident, old.identity⟩ := by
  cases node <;> rfl

theorem identifierNodeString_spec (node : Option IdentifierFields) :
    identifierNodeString node =
      match node with | none => none | some old => some old.ident := by
  cases node <;> rfl

theorem identifierNodeWriteTo_spec (node : Option IdentifierFields) (builder : Option (List Nat)) :
    identifierNodeWriteTo node builder =
      match node, builder with
      | some old, some initial => (true, some (initial ++ old.ident))
      | _, _ => (false, builder) := by
  cases node <;> cases builder <;> rfl

theorem identifierNodeTree_spec (node : Option IdentifierFields) :
    identifierNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem identifierNodeCopy_spec (node : Option IdentifierFields) :
    identifierNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨9, old.pos, old.tree, old.ident, old.identity + 1⟩ := by
  cases node <;> rfl

theorem identifierNodeCopy_fresh (old copy : IdentifierFields)
    (copied : identifierNodeCopy (some old) = some copy) : copy.identity ≠ old.identity := by
  rw [identifierNodeCopy_spec] at copied
  cases copied
  exact Nat.ne_of_gt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
