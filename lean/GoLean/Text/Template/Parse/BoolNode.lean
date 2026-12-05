namespace GoLean.Text.Template.Parse

/-- Node and tree identities are distinct projections. Tree identifiers are
supplied by the caller and an absent identifier denotes a nil tree. -/
structure BoolNodeFields where
  nodeType : Int
  pos : Int
  tree : Option Int
  value : Bool

private def boolText (value : Bool) : String := if value then "true" else "false"

def boolNodeString (node : Option BoolNodeFields) : Option String :=
  node.map fun fields => boolText fields.value

def boolNodeWriteTo (node : Option BoolNodeFields) (builder : Option (List Nat)) :
    Option (List Nat) :=
  (boolNodeString node).bind fun text =>
    builder.map fun initial => initial ++ text.toUTF8.data.toList.map UInt8.toNat

def boolNodeTree (node : Option BoolNodeFields) : Option (Option Int) :=
  node.map BoolNodeFields.tree

/-- The Boolean records that Go returns a fresh node. The fixed node type is
the numeric value of NodeBool in the pinned enumeration. -/
def boolNodeCopy (node : Option BoolNodeFields) : Option (BoolNodeFields × Bool) :=
  node.map fun fields => ({ fields with nodeType := 2 }, true)

theorem boolNodeString_spec (node : Option BoolNodeFields) :
    boolNodeString node =
      match node with
      | none => none
      | some fields => some (if fields.value then "true" else "false") := by
  cases node <;> rfl

theorem boolNodeWriteTo_spec (node : Option BoolNodeFields) (builder : Option (List Nat)) :
    boolNodeWriteTo node builder =
      match node, builder with
      | some fields, some initial =>
        some (initial ++ if fields.value then [116, 114, 117, 101] else [102, 97, 108, 115, 101])
      | _, _ => none := by
  cases node with
  | none => rfl
  | some fields =>
    cases builder with
    | none => rfl
    | some initial => cases h : fields.value <;> simp [boolNodeWriteTo, boolNodeString, boolText, h] <;> decide +kernel

theorem boolNodeTree_spec (node : Option BoolNodeFields) :
    boolNodeTree node =
      match node with
      | none => none
      | some fields => some fields.tree := by
  cases node <;> rfl

theorem boolNodeCopy_spec (node : Option BoolNodeFields) :
    boolNodeCopy node =
      match node with
      | none => none
      | some { pos, tree, value, .. } => some (⟨2, pos, tree, value⟩, true) := by
  cases node with
  | none => rfl
  | some fields => cases fields <;> rfl

end GoLean.Text.Template.Parse
