namespace GoLean.Text.Template.Parse

structure ElseNodeTree where
  identity : Nat
  leftDelim : List Nat
  rightDelim : List Nat

structure ElseNodeFields where
  nodeType : Int
  pos : Int
  line : Int
  tree : Option ElseNodeTree
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:823–825.
The method returns the canonical tag without dereferencing its receiver. -/
def elseNodeType (_node : Option ElseNodeFields) : Int := 6

theorem elseNodeType_spec (node : Option ElseNodeFields) :
    elseNodeType node = 6 := rfl

/-- Go 1.27.0, src/text/template/parse/node.go:827–829. -/
def elseNodeString (node : Option ElseNodeFields) : Option (List Nat) := do
  let old ← node
  let tree ← old.tree
  return tree.leftDelim ++ [101, 108, 115, 101] ++ tree.rightDelim

/-- Go 1.27.0, src/text/template/parse/node.go:831–833. -/
def elseNodeWriteTo (node : Option ElseNodeFields) (builder : Option (List Nat)) :
    Bool × Option (List Nat) :=
  match elseNodeString node, builder with
  | some text, some initial => (true, some (initial ++ text))
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:835–837. -/
def elseNodeTree (node : Option ElseNodeFields) : Option (Option ElseNodeTree) :=
  node.map ElseNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:819–821 and 839–841.
newElse constructs a node with the canonical tag and accepts a nil tree. -/
def elseNodeCopy (node : Option ElseNodeFields) : Option ElseNodeFields :=
  node.map fun old => {old with nodeType := 6, identity := old.identity + 1}

theorem elseNodeString_spec (node : Option ElseNodeFields) :
    elseNodeString node =
      match node with
      | none => none
      | some old => old.tree.map fun tree => List.flatten [tree.leftDelim, [101, 108, 115, 101], tree.rightDelim] := by
  cases node with
  | none => rfl
  | some old => cases h : old.tree <;> simp [elseNodeString, h, List.append_assoc]

theorem elseNodeWriteTo_spec (node : Option ElseNodeFields) (builder : Option (List Nat)) :
    elseNodeWriteTo node builder =
      match node, builder with
      | some old, some initial =>
        match old.tree with
        | some tree => (true, some (initial ++ tree.leftDelim ++ [101, 108, 115, 101] ++ tree.rightDelim))
        | none => (false, builder)
      | _, _ => (false, builder) := by
  cases node with
  | none => cases builder <;> rfl
  | some old =>
    cases h : old.tree <;> cases builder <;>
      simp [elseNodeWriteTo, elseNodeString, h, List.append_assoc]

theorem elseNodeTree_spec (node : Option ElseNodeFields) :
    elseNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem elseNodeCopy_spec (node : Option ElseNodeFields) :
    elseNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨6, old.pos, old.line, old.tree, old.identity + 1⟩ := by
  cases node <;> rfl

theorem elseNodeCopy_fresh (old copy : ElseNodeFields)
    (copied : elseNodeCopy (some old) = some copy) : copy.identity ≠ old.identity := by
  rw [elseNodeCopy_spec] at copied
  cases copied
  exact Nat.ne_of_gt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
