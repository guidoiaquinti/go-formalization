import GoLean.Reflect.CanRangeFunc

namespace GoLean.Reflect.TypeCanSeq

open GoLean.Reflect.CanRangeFunc (Signature canRangeFunc)

structure Input where
  kind : Nat
  arrayElement : Bool
  sendOnly : Bool
  signature : Option Signature

private def immediateKinds : List Nat :=
  [2,3,4,5,6,7,8,9,10,11,12,17,18,21,23,24]

/-- Go 1.27.0, src/reflect/type.go:904–914. Kind dispatch does
not inspect channel direction. Pointer capability depends on the
element kind; a function requests one callback argument. -/
def typeCanSeq (t : Input) : Bool :=
  if immediateKinds.contains t.kind then true
  else if t.kind == 19 then canRangeFunc t.signature 1
  else if t.kind == 22 then t.arrayElement
  else false

theorem typeCanSeq_function (arrayElement sendOnly : Bool) (signature : Option Signature) :
    typeCanSeq ⟨19, arrayElement, sendOnly, signature⟩ = canRangeFunc signature 1 := rfl

theorem typeCanSeq_pointer (arrayElement sendOnly : Bool) (signature : Option Signature) :
    typeCanSeq ⟨22, arrayElement, sendOnly, signature⟩ = arrayElement := rfl

theorem typeCanSeq_channel (arrayElement sendOnly : Bool) (signature : Option Signature) :
    typeCanSeq ⟨18, arrayElement, sendOnly, signature⟩ = true := rfl

theorem typeCanSeq_builtin (kind : Nat) (arrayElement sendOnly : Bool) (signature : Option Signature)
    (immediate : kind ∈ ([2,3,4,5,6,7,8,9,10,11,12,17,18,21,23,24] : List Nat)) :
    typeCanSeq ⟨kind, arrayElement, sendOnly, signature⟩ = true := by
  simp [typeCanSeq, immediateKinds, immediate]

theorem typeCanSeq_other (kind : Nat) (arrayElement sendOnly : Bool) (signature : Option Signature)
    (other : kind ∉ ([2,3,4,5,6,7,8,9,10,11,12,17,18,21,23,24] : List Nat))
    (notFunc : kind ≠ 19) (notPtr : kind ≠ 22) :
    typeCanSeq ⟨kind, arrayElement, sendOnly, signature⟩ = false := by
  simp [typeCanSeq, immediateKinds, other, notFunc, notPtr]

end GoLean.Reflect.TypeCanSeq
