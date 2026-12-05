namespace GoLean.Text.Template.Parse

structure CommentTree where
  identity : Nat
  leftDelim : List Nat
  rightDelim : List Nat

structure CommentFields where
  identity : Nat
  nodeType : Int
  pos : Int
  tree : Option CommentTree
  text : List Nat

/-- Go 1.27.0, src/text/template/parse/node.go:173–177.
A missing receiver, its missing tree, or a missing builder panics before
the first delimiter is written. Ordinary builder writes preserve raw bytes. -/
def commentNodeWriteTo (node : Option CommentFields) (builder : Option (List Nat)) :
    Bool × Option (List Nat) :=
  match node, builder with
  | some fields, some initial =>
    match fields.tree with
    | some tree => (true, some (((initial ++ tree.leftDelim) ++ fields.text) ++ tree.rightDelim))
    | none => (false, builder)
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:167–171. -/
def commentNodeString (node : Option CommentFields) : Option (List Nat) :=
  let written := commentNodeWriteTo node (some [])
  if written.1 then written.2 else none

/-- Go 1.27.0, src/text/template/parse/node.go:179–181. -/
def commentNodeTree (node : Option CommentFields) : Option (Option CommentTree) :=
  node.map CommentFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:183–185.
The source NodeType is discarded in favor of NodeComment. -/
def commentNodeCopy (node : Option CommentFields) : Option CommentFields :=
  node.map fun old => {old with identity := old.identity + 1, nodeType := 20}

theorem commentNodeWriteTo_spec (node : Option CommentFields) (builder : Option (List Nat)) :
    commentNodeWriteTo node builder =
      match node, builder with
      | some fields, some initial =>
        match fields.tree with
        | some tree => (true, some (initial ++ [tree.leftDelim, fields.text, tree.rightDelim].flatten))
        | none => (false, builder)
      | _, _ => (false, builder) := by
  cases node with
  | none => rfl
  | some fields =>
    cases builder with
    | none => rfl
    | some initial => cases h : fields.tree <;> simp [commentNodeWriteTo, h, List.append_assoc]

theorem commentNodeString_spec (node : Option CommentFields) :
    commentNodeString node =
      node.bind fun fields =>
        fields.tree.map fun tree => [tree.leftDelim, fields.text, tree.rightDelim].flatten := by
  cases node with
  | none => rfl
  | some fields => cases h : fields.tree <;> simp [commentNodeString, commentNodeWriteTo, h, List.append_assoc]

theorem commentNodeTree_spec (node : Option CommentFields) :
    commentNodeTree node =
      match node with | none => none | some fields => some fields.tree := by
  cases node <;> rfl

theorem commentNodeCopy_spec (node : Option CommentFields) :
    commentNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨old.identity + 1, 20, old.pos, old.tree, old.text⟩ := by
  cases node <;> rfl

theorem commentNodeCopy_fresh (old copy : CommentFields)
    (copied : commentNodeCopy (some old) = some copy) : copy.identity ≠ old.identity := by
  rw [commentNodeCopy_spec] at copied
  cases copied
  exact Nat.ne_of_gt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
