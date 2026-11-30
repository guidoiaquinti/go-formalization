namespace GoLean.Compiler.TypeCompositeAccess

/-- Resolved kind and payload identities for ordinary composite metadata.
    Go 1.27.0 cmd/compile/internal/types/type.go:885–898, 1348–1412, 1481–1484 and 1544–1547. -/
inductive CompositeType where
  | other
  | pointer (element : Nat)
  | unsafePointer
  | array (element bound : Nat)
  | channel (element direction : Nat)
  | interfaceType
  | map (key element : Nat)
  | slice (element : Nat)
  | stringType
  | structType

def isPtr : CompositeType → Bool | .pointer _ => true | _ => false
def isUnsafePtr : CompositeType → Bool | .unsafePointer => true | _ => false
def isArray : CompositeType → Bool | .array _ _ => true | _ => false
def isChan : CompositeType → Bool | .channel _ _ => true | _ => false
def isInterface : CompositeType → Bool | .interfaceType => true | _ => false
def isMap : CompositeType → Bool | .map _ _ => true | _ => false
def isSlice : CompositeType → Bool | .slice _ => true | _ => false
def isString : CompositeType → Bool | .stringType => true | _ => false
def isStruct : CompositeType → Bool | .structType => true | _ => false

def elem : CompositeType → Option Nat
  | .pointer n | .array n _ | .channel n _ | .map _ n | .slice n => some n
  | _ => none

def numElem : CompositeType → Option Nat | .array _ n => some n | _ => none
def chanDir : CompositeType → Option Nat | .channel _ n => some n | _ => none

theorem isPtr_regular (n : Nat) : isPtr (.pointer n) = true ∧ isPtr .unsafePointer = false := ⟨rfl,rfl⟩
theorem isUnsafePtr_distinct (n : Nat) : isUnsafePtr .unsafePointer = true ∧ isUnsafePtr (.pointer n) = false := ⟨rfl,rfl⟩
theorem isArray_array (n b : Nat) : isArray (.array n b) = true := rfl
theorem isChan_channel (n d : Nat) : isChan (.channel n d) = true := rfl
theorem isInterface_interface : isInterface .interfaceType = true := rfl
theorem isMap_map (k v : Nat) : isMap (.map k v) = true := rfl
theorem isSlice_slice (n : Nat) : isSlice (.slice n) = true := rfl
theorem isString_string : isString .stringType = true := rfl
theorem isStruct_struct : isStruct .structType = true := rfl
theorem elem_map (k v : Nat) : elem (.map k v) = some v := rfl
theorem numElem_array (n b : Nat) : numElem (.array n b) = some b := rfl
theorem chanDir_channel (n d : Nat) : chanDir (.channel n d) = some d := rfl

end GoLean.Compiler.TypeCompositeAccess
