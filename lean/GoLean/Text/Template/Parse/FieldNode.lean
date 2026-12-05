namespace GoLean.Text.Template.Parse

structure FieldNodeFields where
  nodeType : Int
  pos : Int
  tree : Int
  identifiers : Option (List (List Nat))
  identity : Nat
  identifierBacking : Nat

private abbrev FieldBuilder := Option (List Nat)
private abbrev FieldWrite := Bool × FieldBuilder

private def writeIdentifiers : List (List Nat) → FieldBuilder → FieldWrite
  | [], builder => (true, builder)
  | id :: rest, some builder => writeIdentifiers rest (some ((builder ++ [46]) ++ id))
  | _ :: _, none => (false, none)

/-- Go 1.27.0, src/text/template/parse/node.go:514–519.
An empty identifier slice performs no writes, even for a nil builder. -/
def fieldNodeWriteTo (node : Option FieldNodeFields) (builder : FieldBuilder) : FieldWrite :=
  match node with
  | none => (false, builder)
  | some old => writeIdentifiers (old.identifiers.getD []) builder

/-- Go 1.27.0, src/text/template/parse/node.go:508–512. -/
def fieldNodeString (node : Option FieldNodeFields) : Option (List Nat) :=
  let written := fieldNodeWriteTo node (some [])
  if written.1 then written.2 else none

/-- Go 1.27.0, src/text/template/parse/node.go:521–523.
Tree tag zero represents a nil pointer. -/
def fieldNodeTree (node : Option FieldNodeFields) : Option Int :=
  node.map FieldNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:525–527.
Append the identifiers to a nonnil empty slice. The fresh backing tag
represents storage independence for observable, nonempty entries. -/
def fieldNodeCopy (node : Option FieldNodeFields) : Option FieldNodeFields :=
  node.map fun old => {
    old with
    nodeType := 8
    identifiers := some ([] ++ old.identifiers.getD [])
    identity := old.identity + 1
    identifierBacking := old.identifierBacking + 1
  }

private theorem writeIdentifiers_spec (ids : List (List Nat)) (initial : List Nat) :
    writeIdentifiers ids (some initial) =
      (true, some (initial ++ ids.flatMap (fun id => 46 :: id))) := by
  induction ids generalizing initial with
  | nil => simp [writeIdentifiers]
  | cons id rest ih =>
    rw [writeIdentifiers, ih, List.append_assoc, List.append_assoc]
    rfl

theorem fieldNodeWriteTo_spec (node : Option FieldNodeFields) (builder : FieldBuilder) :
    fieldNodeWriteTo node builder =
      match node, builder with
      | none, _ => (false, builder)
      | some old, some initial =>
        (true, some (initial ++ (old.identifiers.getD []).flatMap (fun id => 46 :: id)))
      | some old, none => ((old.identifiers.getD []).isEmpty, none) := by
  cases node with
  | none => cases builder <;> rfl
  | some old =>
    cases builder with
    | none => cases h : old.identifiers.getD [] <;> simp [fieldNodeWriteTo, writeIdentifiers, h]
    | some initial => exact writeIdentifiers_spec (old.identifiers.getD []) initial

theorem fieldNodeString_spec (node : Option FieldNodeFields) :
    fieldNodeString node = node.map (fun old =>
      (old.identifiers.getD []).flatMap (fun id => 46 :: id)) := by
  cases node <;> simp [fieldNodeString, fieldNodeWriteTo_spec]

theorem fieldNodeTree_spec (node : Option FieldNodeFields) :
    fieldNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem fieldNodeCopy_spec (node : Option FieldNodeFields) :
    fieldNodeCopy node =
      match node with
      | none => none
      | some old =>
        some ⟨8, old.pos, old.tree, some (old.identifiers.getD []),
          old.identity + 1, old.identifierBacking + 1⟩ := by
  cases node <;> rfl

theorem fieldNodeCopy_fresh (old copy : FieldNodeFields)
    (copied : fieldNodeCopy (some old) = some copy) :
    copy.identity ≠ old.identity ∧ copy.identifierBacking ≠ old.identifierBacking := by
  rw [fieldNodeCopy_spec] at copied
  cases copied
  exact ⟨Nat.ne_of_gt (Nat.lt_succ_self _), Nat.ne_of_gt (Nat.lt_succ_self _)⟩

end GoLean.Text.Template.Parse
