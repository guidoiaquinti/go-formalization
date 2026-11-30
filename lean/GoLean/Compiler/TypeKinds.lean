namespace GoLean.Compiler.TypeKinds

/-- Go 1.27.0 cmd/compile/internal/types/type.go:28–82, 125–129.
    Tags distinguish the four untyped numeric singleton identities. -/
structure KindView where
  code : Nat
  untyped : Nat := 0

def typeKind (t : KindView) : Nat := t.code
def typeIsKind (t : Option KindView) (wanted : Nat) : Bool :=
  (t.map (fun k => typeKind k == wanted)).getD false

def typeIsBoolean (t : KindView) : Bool := t.code == 16
def typeIsInteger (t : KindView) : Bool :=
  (1 ≤ t.code && t.code ≤ 11) || t.untyped == 1 || t.untyped == 2
def typeIsSigned (t : KindView) : Bool :=
  t.code == 1 || t.code == 3 || t.code == 5 || t.code == 7 || t.code == 9
def typeIsUnsigned (t : KindView) : Bool :=
  t.code == 2 || t.code == 4 || t.code == 6 || t.code == 8 || t.code == 10 || t.code == 11
def typeIsFloat (t : KindView) : Bool :=
  t.code == 14 || t.code == 15 || t.untyped == 3
def typeIsComplex (t : KindView) : Bool :=
  t.code == 12 || t.code == 13 || t.untyped == 4
def typeIsScalar (t : KindView) : Bool := 1 ≤ t.code && t.code ≤ 16
def typeIsUintptr (t : KindView) : Bool := t.code == 11

/-- Pinned type.go:87–94. The low two bits are receive and send. -/
def channelCanRecv (direction : Nat) : Bool := direction.testBit 0
def channelCanSend (direction : Nat) : Bool := direction.testBit 1

theorem typeKind_project (t : KindView) : typeKind t = t.code := rfl
theorem typeIsKind_nil (wanted : Nat) : typeIsKind none wanted = false := rfl
theorem typeIsBoolean_bool : typeIsBoolean ⟨16,0⟩ = true := rfl
theorem typeIsInteger_untyped :
    typeIsInteger ⟨29,2⟩ = true ∧ typeIsInteger ⟨29,0⟩ = false := by decide
theorem typeIsSigned_int8 : typeIsSigned ⟨1,0⟩ = true ∧ typeIsSigned ⟨2,0⟩ = false := by decide
theorem typeIsUnsigned_uintptr : typeIsUnsigned ⟨11,0⟩ = true := rfl
theorem typeIsFloat_untyped :
    typeIsFloat ⟨29,3⟩ = true ∧ typeIsFloat ⟨29,0⟩ = false := by decide
theorem typeIsComplex_untyped :
    typeIsComplex ⟨29,4⟩ = true ∧ typeIsComplex ⟨29,0⟩ = false := by decide
theorem typeIsScalar_untyped : typeIsScalar ⟨29,1⟩ = false := by decide
theorem typeIsUintptr_distinct : typeIsUintptr ⟨11,0⟩ = true ∧ typeIsUintptr ⟨10,0⟩ = false := by decide
theorem channelCanRecv_only : channelCanRecv 1 = true ∧ channelCanRecv 2 = false := by decide
theorem channelCanSend_only : channelCanSend 2 = true ∧ channelCanSend 1 = false := by decide

end GoLean.Compiler.TypeKinds
