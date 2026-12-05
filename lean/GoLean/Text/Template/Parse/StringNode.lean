namespace GoLean.Text.Template.Parse

structure StringNodeFields where
  nodeType : Int
  pos : Int
  tree : Int
  quoted : List Nat
  text : List Nat
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:767–769.
Return the original spelling, including quotes when supplied. -/
def stringNodeString (node : Option StringNodeFields) : Option (List Nat) :=
  node.map StringNodeFields.quoted

/-- Go 1.27.0, src/text/template/parse/node.go:771–773. -/
def stringNodeWriteTo (node : Option StringNodeFields) (builder : Option (List Nat)) :
    Bool × Option (List Nat) :=
  match stringNodeString node, builder with
  | some quoted, some initial => (true, some (initial ++ quoted))
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:775–777. -/
def stringNodeTree (node : Option StringNodeFields) : Option Int :=
  node.map StringNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:763–765 and 779–781.
newString preserves both representations and accepts a nil tree. -/
def stringNodeCopy (node : Option StringNodeFields) : Option StringNodeFields :=
  node.map fun old => {old with nodeType := 16, identity := old.identity + 1}

theorem stringNodeString_spec (node : Option StringNodeFields) :
    stringNodeString node =
      match node with | none => none | some old => some old.quoted := by
  cases node <;> rfl

theorem stringNodeWriteTo_spec (node : Option StringNodeFields) (builder : Option (List Nat)) :
    stringNodeWriteTo node builder =
      match node, builder with
      | some old, some initial => (true, some (initial ++ old.quoted))
      | _, _ => (false, builder) := by
  cases node <;> cases builder <;> rfl

theorem stringNodeTree_spec (node : Option StringNodeFields) :
    stringNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem stringNodeCopy_spec (node : Option StringNodeFields) :
    stringNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨16, old.pos, old.tree, old.quoted, old.text, old.identity + 1⟩ := by
  cases node <;> rfl

theorem stringNodeCopy_fresh (old copy : StringNodeFields)
    (copied : stringNodeCopy (some old) = some copy) : copy.identity ≠ old.identity := by
  rw [stringNodeCopy_spec] at copied
  cases copied
  exact Nat.ne_of_gt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
