namespace GoLean.Text.Template.Parse

structure EndNodeTree where
  identity : Nat
  leftDelim : List Nat
  rightDelim : List Nat

structure EndNodeFields where
  nodeType : Int
  pos : Int
  tree : Option EndNodeTree
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:795–797. -/
def endNodeString (node : Option EndNodeFields) : Option (List Nat) := do
  let old ← node
  let tree ← old.tree
  return tree.leftDelim ++ [101, 110, 100] ++ tree.rightDelim

/-- Go 1.27.0, src/text/template/parse/node.go:799–801. -/
def endNodeWriteTo (node : Option EndNodeFields) (builder : Option (List Nat)) :
    Bool × Option (List Nat) :=
  match endNodeString node, builder with
  | some text, some initial => (true, some (initial ++ text))
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:803–805. -/
def endNodeTree (node : Option EndNodeFields) : Option (Option EndNodeTree) :=
  node.map EndNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:791–793 and 807–809.
newEnd constructs a node with the canonical tag and accepts a nil tree. -/
def endNodeCopy (node : Option EndNodeFields) : Option EndNodeFields :=
  node.map fun old => {old with nodeType := 7, identity := old.identity + 1}

theorem endNodeString_spec (node : Option EndNodeFields) :
    endNodeString node =
      match node with
      | none => none
      | some old => old.tree.map fun tree => List.flatten [tree.leftDelim, [101, 110, 100], tree.rightDelim] := by
  cases node with
  | none => rfl
  | some old => cases h : old.tree <;> simp [endNodeString, h, List.append_assoc]

theorem endNodeWriteTo_spec (node : Option EndNodeFields) (builder : Option (List Nat)) :
    endNodeWriteTo node builder =
      match node, builder with
      | some old, some initial =>
        match old.tree with
        | some tree => (true, some (initial ++ tree.leftDelim ++ [101, 110, 100] ++ tree.rightDelim))
        | none => (false, builder)
      | _, _ => (false, builder) := by
  cases node with
  | none => cases builder <;> rfl
  | some old =>
    cases h : old.tree <;> cases builder <;>
      simp [endNodeWriteTo, endNodeString, h, List.append_assoc]

theorem endNodeTree_spec (node : Option EndNodeFields) :
    endNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem endNodeCopy_spec (node : Option EndNodeFields) :
    endNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨7, old.pos, old.tree, old.identity + 1⟩ := by
  cases node <;> rfl

theorem endNodeCopy_fresh (old copy : EndNodeFields)
    (copied : endNodeCopy (some old) = some copy) : copy.identity ≠ old.identity := by
  rw [endNodeCopy_spec] at copied
  cases copied
  exact Nat.ne_of_gt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
