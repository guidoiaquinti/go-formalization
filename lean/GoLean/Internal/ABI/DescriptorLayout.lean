import GoLean.Internal.ABI.FuncType

namespace GoLean.Internal.ABI

def arrayDescriptorSizes (ptrSize : Nat) : Nat × Nat :=
  (commonSize ptrSize + 3 * ptrSize, 0)

def chanDescriptorSizes (ptrSize : Nat) : Nat × Nat :=
  (commonSize ptrSize + 2 * ptrSize, 0)

def funcDescriptorSizes (t : FuncMetadata) : Nat × Nat :=
  (commonSize t.ptrSize + t.ptrSize, (funcNumIn t + funcNumOut t) * t.ptrSize)

def itabSize (ptrSize methods : Nat) (implemented : Bool) : Nat :=
  let base := 4 * ptrSize
  if implemented then base + (methods - 1) * ptrSize else base

def itabTypeOff (ptrSize : Nat) : Nat := ptrSize

theorem arrayDescriptorSizes_example : arrayDescriptorSizes 8 = (72,0) := rfl
theorem chanDescriptorSizes_example : chanDescriptorSizes 8 = (64,0) := rfl
theorem funcDescriptorSizes_example :
    funcDescriptorSizes ⟨8,false,2,32769,[]⟩ = (56,24) := rfl
theorem itabSize_example : itabSize 8 3 true = 48 := rfl
theorem itabTypeOff_example : itabTypeOff 4 = 4 ∧ itabTypeOff 8 = 8 := ⟨rfl,rfl⟩

end GoLean.Internal.ABI
