import GoLean.Internal.ABI.BoundsLayout

namespace GoLean.Internal.ABI

structure FuncMetadata where
  ptrSize : Nat
  uncommon : Bool
  inCount : Nat
  outCount : Nat
  params : List Nat

structure ParamSlice where
  offset : Nat
  entries : List Nat

def funcNumIn (t : FuncMetadata) : Nat := t.inCount
def funcNumOut (t : FuncMetadata) : Nat := t.outCount % 32768
def funcIsVariadic (t : FuncMetadata) : Bool := t.outCount / 32768 != 0

private def paramsOffset (t : FuncMetadata) : Nat :=
  commonSize t.ptrSize + t.ptrSize + (if t.uncommon then 16 else 0)

def funcInSlice (t : FuncMetadata) : Option ParamSlice :=
  if funcNumIn t == 0 then none
  else some ⟨paramsOffset t, t.params.take (funcNumIn t)⟩

def funcOutSlice (t : FuncMetadata) : Option ParamSlice :=
  if funcNumOut t == 0 then none
  else some ⟨paramsOffset t + funcNumIn t * t.ptrSize,
    (t.params.drop (funcNumIn t)).take (funcNumOut t)⟩

private def paramAt (params : Option ParamSlice) (index : Int) : Option Nat := do
  if index < 0 then none else (← params).entries[index.toNat]?

def funcIn (t : FuncMetadata) (i : Int) : Option Nat := paramAt (funcInSlice t) i
def funcOut (t : FuncMetadata) (i : Int) : Option Nat := paramAt (funcOutSlice t) i

private def exampleMetadata : FuncMetadata := ⟨8,true,2,32769,[3,4,7]⟩

theorem funcNumIn_example : funcNumIn exampleMetadata = 2 := rfl
theorem funcNumOut_example : funcNumOut exampleMetadata = 1 := rfl
theorem funcIsVariadic_example : funcIsVariadic exampleMetadata = true := rfl
theorem funcInSlice_example : funcInSlice exampleMetadata = some ⟨72,[3,4]⟩ := rfl
theorem funcOutSlice_example : funcOutSlice exampleMetadata = some ⟨88,[7]⟩ := rfl
theorem funcIn_example : funcIn exampleMetadata 1 = some 4 := rfl
theorem funcOut_example : funcOut exampleMetadata 1 = none := rfl

end GoLean.Internal.ABI
