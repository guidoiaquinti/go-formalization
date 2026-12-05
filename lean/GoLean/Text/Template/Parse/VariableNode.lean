namespace GoLean.Text.Template.Parse

structure VariableNodeFields where
  nodeType : Int
  pos : Int
  tree : Int
  identifiers : Option (List (List Nat))
  identity : Nat
  identifierBacking : Nat

private abbrev VariableBuilder := Option (List Nat)
private abbrev VariableWrite := Bool × VariableBuilder

private def writeSuffix : List (List Nat) → VariableBuilder → VariableWrite
  | [], builder => (true, builder)
  | id :: rest, some builder => writeSuffix rest (some ((builder ++ [46]) ++ id))
  | _ :: _, none => (false, none)

private def writeVariableIdentifiers : List (List Nat) → VariableBuilder → VariableWrite
  | [], builder => (true, builder)
  | id :: rest, some builder => writeSuffix rest (some (builder ++ id))
  | _ :: _, none => (false, none)

private def variableBytes : List (List Nat) → List Nat
  | [] => []
  | first :: rest => first ++ rest.flatMap (fun id => 46 :: id)

/-- Go 1.27.0, src/text/template/parse/node.go:409–416.
Write the first identifier without a leading period. An empty identifier
 slice leaves even a nil builder untouched. -/
def variableNodeWriteTo (node : Option VariableNodeFields) (builder : VariableBuilder) : VariableWrite :=
  match node with
  | none => (false, builder)
  | some old => writeVariableIdentifiers (old.identifiers.getD []) builder

/-- Go 1.27.0, src/text/template/parse/node.go:403–407. -/
def variableNodeString (node : Option VariableNodeFields) : Option (List Nat) :=
  let written := variableNodeWriteTo node (some [])
  if written.1 then written.2 else none

/-- Go 1.27.0, src/text/template/parse/node.go:418–420.
Tree tag zero represents a nil pointer. -/
def variableNodeTree (node : Option VariableNodeFields) : Option Int :=
  node.map VariableNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:422–424.
Append the identifiers to a nonnil empty slice. The fresh backing tag
represents storage independence for observable, nonempty entries. -/
def variableNodeCopy (node : Option VariableNodeFields) : Option VariableNodeFields :=
  node.map fun old => {
    old with
    nodeType := 18
    identifiers := some ([] ++ old.identifiers.getD [])
    identity := old.identity + 1
    identifierBacking := old.identifierBacking + 1
  }

private theorem writeSuffix_spec (ids : List (List Nat)) (initial : List Nat) :
    writeSuffix ids (some initial) =
      (true, some (initial ++ ids.flatMap (fun id => 46 :: id))) := by
  induction ids generalizing initial with
  | nil => simp [writeSuffix]
  | cons id rest ih =>
    rw [writeSuffix, ih, List.append_assoc, List.append_assoc]
    rfl

theorem variableNodeWriteTo_spec (node : Option VariableNodeFields) (builder : VariableBuilder) :
    variableNodeWriteTo node builder =
      match node, builder with
      | none, _ => (false, builder)
      | some old, some initial =>
        (true, some (initial ++ variableBytes (old.identifiers.getD [])))
      | some old, none => ((old.identifiers.getD []).isEmpty, none) := by
  cases node with
  | none => cases builder <;> rfl
  | some old =>
    cases builder with
    | none => cases h : old.identifiers.getD [] <;> simp [variableNodeWriteTo, writeVariableIdentifiers, h]
    | some initial =>
      cases h : old.identifiers.getD [] with
      | nil => simp [variableNodeWriteTo, writeVariableIdentifiers, variableBytes, h]
      | cons head tail =>
        simp [variableNodeWriteTo, writeVariableIdentifiers, variableBytes, h,
          writeSuffix_spec, List.append_assoc]

theorem variableNodeString_spec (node : Option VariableNodeFields) :
    variableNodeString node = node.map (fun old =>
      variableBytes (old.identifiers.getD [])) := by
  cases node <;> simp [variableNodeString, variableNodeWriteTo_spec]

theorem variableNodeTree_spec (node : Option VariableNodeFields) :
    variableNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem variableNodeCopy_spec (node : Option VariableNodeFields) :
    variableNodeCopy node =
      match node with
      | none => none
      | some old =>
        some ⟨18, old.pos, old.tree, some (old.identifiers.getD []),
          old.identity + 1, old.identifierBacking + 1⟩ := by
  cases node <;> rfl

theorem variableNodeCopy_fresh (old copy : VariableNodeFields)
    (copied : variableNodeCopy (some old) = some copy) :
    copy.identity ≠ old.identity ∧ copy.identifierBacking ≠ old.identifierBacking := by
  rw [variableNodeCopy_spec] at copied
  cases copied
  exact ⟨Nat.ne_of_gt (Nat.lt_succ_self _), Nat.ne_of_gt (Nat.lt_succ_self _)⟩

end GoLean.Text.Template.Parse
