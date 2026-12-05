import GoLean.Strconv.QuoteString

namespace GoLean.Text.Template.Parse

structure TextNodeFields where
  nodeType : Int
  pos : Int
  tree : Int
  text : Option (List Nat)
  identity : Nat
  textBacking : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:15 and 139–141.
Supports the package default %s and the test override %q. Both
format the text bytes; nil and empty slices have the same rendering. -/
def textNodeString (node : Option TextNodeFields) (quoted : Bool) : Option (List Nat) :=
  node.map fun old =>
    let bytes := old.text.getD []
    if quoted then GoLean.Strconv.QuoteString.quote bytes else bytes

/-- Go 1.27.0, src/text/template/parse/node.go:143–145. -/
def textNodeWriteTo (node : Option TextNodeFields) (builder : Option (List Nat)) (quoted : Bool) :
    Bool × Option (List Nat) :=
  match textNodeString node quoted, builder with
  | some text, some initial => (true, some (initial ++ text))
  | _, _ => (false, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:147–149. -/
def textNodeTree (node : Option TextNodeFields) : Option Int :=
  node.map TextNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:151–153.
Append to a nonnil empty slice, with independent backing for nonempty bytes. -/
def textNodeCopy (node : Option TextNodeFields) : Option TextNodeFields :=
  node.map fun old => {
    old with
    nodeType := 0
    text := some ([] ++ old.text.getD [])
    identity := old.identity + 1
    textBacking := old.textBacking + 1
  }

theorem textNodeString_spec (node : Option TextNodeFields) (quoted : Bool) :
    textNodeString node quoted =
      match node with
      | none => none
      | some old => some (if quoted then GoLean.Strconv.QuoteString.quote (old.text.getD []) else old.text.getD []) := by
  cases node <;> rfl

theorem textNodeWriteTo_spec (node : Option TextNodeFields) (builder : Option (List Nat)) (quoted : Bool) :
    textNodeWriteTo node builder quoted =
      match node, builder with
      | some old, some initial =>
        (true, some (initial ++ if quoted then GoLean.Strconv.QuoteString.quote (old.text.getD []) else old.text.getD []))
      | _, _ => (false, builder) := by
  cases node <;> cases builder <;> rfl

theorem textNodeTree_spec (node : Option TextNodeFields) :
    textNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem textNodeCopy_spec (node : Option TextNodeFields) :
    textNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨0, old.pos, old.tree, some (old.text.getD []), old.identity + 1, old.textBacking + 1⟩ := by
  cases node <;> rfl

theorem textNodeCopy_fresh (old copy : TextNodeFields)
    (copied : textNodeCopy (some old) = some copy) :
    copy.identity ≠ old.identity ∧ copy.textBacking ≠ old.textBacking := by
  rw [textNodeCopy_spec] at copied
  cases copied
  exact ⟨Nat.ne_of_gt (Nat.lt_succ_self _), Nat.ne_of_gt (Nat.lt_succ_self _)⟩

end GoLean.Text.Template.Parse
