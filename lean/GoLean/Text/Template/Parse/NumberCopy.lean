namespace GoLean.Text.Template.Parse

/-- Floating-point and complex components are represented by their IEEE
bit patterns, which preserves signed zeros and NaN payloads. -/
structure NumberNodeFields where
  nodeType : Int
  pos : Int
  tree : Int
  isInt : Bool
  isUint : Bool
  isFloat : Bool
  isComplex : Bool
  int64 : Int
  uint64 : BitVec 64
  floatBits : BitVec 64
  complexRealBits : BitVec 64
  complexImagBits : BitVec 64
  text : List Nat
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/node.go:744–746.
Tree tag zero stands for a nil tree. -/
def numberNodeTree (node : Option NumberNodeFields) : Option Int :=
  node.map NumberNodeFields.tree

/-- Go 1.27.0, src/text/template/parse/node.go:748–752.
Allocate a node and assign the whole receiver value, including its tag. -/
def numberNodeCopy (node : Option NumberNodeFields) : Option NumberNodeFields :=
  node.map fun old => {old with identity := old.identity + 1}

theorem numberNodeTree_spec (node : Option NumberNodeFields) :
    numberNodeTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem numberNodeCopy_spec (node : Option NumberNodeFields) :
    numberNodeCopy node =
      match node with
      | none => none
      | some old => some ⟨old.nodeType, old.pos, old.tree, old.isInt, old.isUint, old.isFloat,
          old.isComplex, old.int64, old.uint64, old.floatBits, old.complexRealBits, old.complexImagBits,
          old.text, old.identity + 1⟩ := by
  cases node <;> rfl

theorem numberNodeCopy_fresh (old copy : NumberNodeFields)
    (copied : numberNodeCopy (some old) = some copy) : copy.identity ≠ old.identity := by
  rw [numberNodeCopy_spec] at copied
  cases copied
  exact Nat.ne_of_gt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
