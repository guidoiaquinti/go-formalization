import Init.Data.BitVec.Basic

namespace GoLean.Compiler.TypeFieldMetadata

/-- Resolved field metadata for Go 1.27.0 cmd/compile/internal/types/type.go.
    Type and field references have independent opaque identities. -/
structure FieldView where
  identity : Nat
  typeId : Nat
  name : String
  offset : Int
  width : Nat
  flags : BitVec 8

def copyField (f : FieldView) : FieldView := f
def fieldEnd (f : FieldView) : Int := f.offset + Int.ofNat f.width
def isDDD (f : FieldView) : Bool := f.flags.toNat.testBit 0
def nointerface (f : FieldView) : Bool := f.flags.toNat.testBit 1
def setIsDDD (f : FieldView) (b : Bool) : FieldView :=
  { f with flags := if b then f.flags ||| 1 else f.flags &&& 0xfe }
def setNointerface (f : FieldView) (b : Bool) : FieldView :=
  { f with flags := if b then f.flags ||| 2 else f.flags &&& 0xfd }

structure FieldsView where
  contents : List FieldView
  capacity : Nat

inductive Aggregate
  | structureType (fields : FieldsView)
  | tupleType (first second : Nat)
  | resultTypes (types : List Nat)

def fields (s : FieldsView) : FieldsView :=
  if s.contents.isEmpty then ⟨[],0⟩ else s

def field (s : FieldsView) (i : Nat) : Option FieldView := (fields s).contents[i]?

def numFields : Aggregate → Option Nat
  | .structureType s => some (fields s).contents.length
  | .resultTypes ts => some ts.length
  | _ => none

def fieldType (t : Aggregate) (i : Nat) : Option Nat :=
  match t with
  | .structureType s => (field s i).map FieldView.typeId
  | .resultTypes ts => ts[i]?
  | .tupleType a b => [a,b][i]?

def fieldOff (s : FieldsView) (i : Nat) : Option Int := (field s i).map FieldView.offset
def fieldName (s : FieldsView) (i : Nat) : Option String := (field s i).map FieldView.name

private def sample : FieldView := ⟨0,7,"named",12,8,0xf3⟩

theorem copyField_metadata (f : FieldView) : copyField f = f := rfl
theorem fieldEnd_offset : fieldEnd sample = 20 := rfl
theorem isDDD_bit : isDDD sample = true := rfl
theorem nointerface_bit : nointerface sample = true := rfl
theorem setIsDDD_preserves : (setIsDDD sample false).flags = 0xf2 := rfl
theorem setNointerface_preserves : (setNointerface sample false).flags = 0xf1 := rfl
theorem fields_empty (capacity : Nat) : fields ⟨[],capacity⟩ = ⟨[],0⟩ := rfl
theorem field_head : (field ⟨[sample],1⟩ 0).map FieldView.identity = some 0 := rfl
theorem numFields_results (xs : List Nat) : numFields (.resultTypes xs) = some xs.length := rfl
theorem fieldType_tuple (a b : Nat) : fieldType (.tupleType a b) 1 = some b := rfl
theorem fieldOff_value : fieldOff ⟨[sample],1⟩ 0 = some 12 := rfl
theorem fieldName_value : fieldName ⟨[sample],1⟩ 0 = some "named" := rfl

end GoLean.Compiler.TypeFieldMetadata
