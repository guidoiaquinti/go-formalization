namespace GoLean.Text.Template.Parse

/-- Child kind 0 denotes a nil interface, 1 a typed-nil pointer, and
larger tags identify live child nodes. The copy treats the tag opaquely. -/
structure ChainFields where
  nodeType : Int
  pos : Int
  tree : Int
  child : Int
  fields : Option (List (List Nat))
  identity : Nat
  fieldBacking : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:576–578.
Tree tag zero represents a nil tree. A missing receiver panics. -/
def chainTree (node : Option ChainFields) : Option Int :=
  node.map ChainFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:580–582.
The fresh node shares its child and tree. The append starts from a
nonnil empty slice, with a fresh backing tag for observable entries. -/
def chainCopy (node : Option ChainFields) : Option ChainFields :=
  node.map fun old => {
    old with
    nodeType := 3
    fields := some ([] ++ old.fields.getD [])
    identity := old.identity + 1
    fieldBacking := old.fieldBacking + 1
  }

theorem chainTree_spec (node : Option ChainFields) :
    chainTree node =
      match node with
      | none => none
      | some old => some old.tree := by
  cases node <;> rfl

theorem chainCopy_nil : chainCopy none = none := rfl

theorem chainCopy_spec (old : ChainFields) :
    chainCopy (some old) = some
      ⟨3, old.pos, old.tree, old.child, some (old.fields.getD []),
        old.identity + 1, old.fieldBacking + 1⟩ := rfl

theorem chainCopy_fresh (old copy : ChainFields) (copied : chainCopy (some old) = some copy) :
    copy.identity ≠ old.identity ∧ copy.fieldBacking ≠ old.fieldBacking := by
  rw [chainCopy_spec] at copied
  cases copied
  exact ⟨Nat.ne_of_gt (Nat.lt_succ_self _), Nat.ne_of_gt (Nat.lt_succ_self _)⟩

end GoLean.Text.Template.Parse
