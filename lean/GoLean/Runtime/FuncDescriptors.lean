namespace GoLean.Runtime.FuncDescriptors

/-- Go 1.27.0 src/runtime/symtab.go:348–374,849–856. Addresses are used
only as identity and table-membership tokens. Inline metadata is already resolved. -/
def raw (descriptor : Nat) : Nat := descriptor

def funcInfo (descriptor lower upper : Nat) : Nat × Bool :=
  let pointer := raw descriptor
  (pointer, lower ≤ pointer && pointer < upper)

def startLine (ordinary : Nat) (inlineLine : Option Nat) : Nat :=
  inlineLine.getD ordinary

theorem raw_identity (descriptor : Nat) : raw descriptor = descriptor := rfl
theorem funcInfo_inside (descriptor lower upper : Nat)
    (lo : lower ≤ descriptor) (hi : descriptor < upper) :
    funcInfo descriptor lower upper = (descriptor, true) := by
  simp [funcInfo, raw, lo, hi]
theorem startLine_variants (ordinary embedded : Nat) :
    startLine ordinary none = ordinary ∧ startLine ordinary (some embedded) = embedded :=
  ⟨rfl, rfl⟩

end GoLean.Runtime.FuncDescriptors
