import GoLean.Reflect.TypeCanSeq

namespace GoLean.Reflect.TypeCanSeq2

open GoLean.Reflect.TypeCanSeq (Input)
open GoLean.Reflect.CanRangeFunc (Signature canRangeFunc)

private def directKinds : List Nat := [17,21,23,24]

/-- Go 1.27.0, src/reflect/type.go:916–926. Two-value iteration
accepts the four collection kinds, array pointers, and functions
capable of yielding two arguments. -/
def typeCanSeq2 (t : Input) : Bool :=
  if directKinds.contains t.kind then true
  else if t.kind == 19 then canRangeFunc t.signature 2
  else if t.kind == 22 then t.arrayElement
  else false

theorem typeCanSeq2_function (arrayElement sendOnly : Bool) (signature : Option Signature) :
    typeCanSeq2 ⟨19, arrayElement, sendOnly, signature⟩ = canRangeFunc signature 2 := rfl

theorem typeCanSeq2_pointer (arrayElement sendOnly : Bool) (signature : Option Signature) :
    typeCanSeq2 ⟨22, arrayElement, sendOnly, signature⟩ = arrayElement := rfl

theorem typeCanSeq2_direct (kind : Nat) (arrayElement sendOnly : Bool)
    (signature : Option Signature) (direct : kind ∈ ([17,21,23,24] : List Nat)) :
    typeCanSeq2 ⟨kind, arrayElement, sendOnly, signature⟩ = true := by
  simp [typeCanSeq2, directKinds, direct]

theorem typeCanSeq2_other (kind : Nat) (arrayElement sendOnly : Bool)
    (signature : Option Signature) (other : kind ∉ ([17,21,23,24] : List Nat))
    (notFunc : kind ≠ 19) (notPtr : kind ≠ 22) :
    typeCanSeq2 ⟨kind, arrayElement, sendOnly, signature⟩ = false := by
  simp [typeCanSeq2, directKinds, other, notFunc, notPtr]

theorem typeCanSeq2_channel (arrayElement sendOnly : Bool) (signature : Option Signature) :
    typeCanSeq2 ⟨18, arrayElement, sendOnly, signature⟩ = false := rfl

end GoLean.Reflect.TypeCanSeq2
