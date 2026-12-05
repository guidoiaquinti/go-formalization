namespace GoLean.Encoding.Binary

/-- Supported scalar reflection kinds. Named types retain their underlying kind. -/
inductive ScalarKind where
  | bool | int8 | uint8 | int16 | uint16 | int32 | uint32 | int64 | uint64
  | float32 | float64 | complex64 | complex128

private def scalarWidth : ScalarKind → Nat
  | .bool | .int8 | .uint8 => 1
  | .int16 | .uint16 => 2
  | .int32 | .uint32 | .float32 => 4
  | .int64 | .uint64 | .float64 | .complex64 => 8
  | .complex128 => 16

inductive Layout where
  | scalar (width : Nat)
  | typedScalar (kind : ScalarKind)
  | array (length : Nat) (element : Layout)
  | structEmpty
  | structField (field rest : Layout)
  | slice (length : Nat) (element : Layout)
  | pointer (null : Bool) (element : Layout)
  | unsupported
  | invalid

def typeSize : Layout → Option Nat
  | .scalar width => some width
  | .typedScalar kind => some (scalarWidth kind)
  | .array length element => (typeSize element).map (length * ·)
  | .structEmpty => some 0
  | .structField field rest => do
    let n ← typeSize field
    let m ← typeSize rest
    pure (n + m)
  | _ => none

def sizeof : Layout → Except String (Option Nat)
  | .invalid => .error "nil type"
  | layout => .ok (typeSize layout)

def dataSize : Layout → Option Nat
  | .slice length element => (typeSize element).map (length * ·)
  | layout => typeSize layout

def binarySize : Layout → Option Nat
  | .pointer true _ => none
  | .pointer false element => dataSize element
  | layout => dataSize layout

theorem sizeof_unpadded (field rest : Layout) (f r : Nat)
    (fieldSize : typeSize field = some f) (restSize : typeSize rest = some r) :
    sizeof (.structField field rest) = .ok (some (f + r)) := by
  simp [sizeof, typeSize, fieldSize, restSize]

theorem sizeof_unsupported_element (n : Nat) (element : Layout)
    (bad : typeSize element = none) : sizeof (.array n element) = .ok none := by
  simp [sizeof, typeSize, bad]

theorem sizeof_nil : sizeof .invalid = .error "nil type" := rfl

theorem dataSize_slice (n : Nat) (element : Layout) :
    dataSize (.slice n element) = (typeSize element).map (n * ·) := rfl

theorem binarySize_nil (element : Layout) :
    binarySize (.pointer true element) = none := rfl

theorem binarySize_indirect (element : Layout) :
    binarySize (.pointer false element) = dataSize element := rfl

/-- The expected byte contributions of the modeled scalar kinds.
Complex values contribute one lane per real and imaginary component. -/
private def scalarTerms : ScalarKind → List Nat
  | .bool => [1]
  | .int8 => [1]
  | .uint8 => [1]
  | .int16 => [2]
  | .uint16 => [2]
  | .int32 => [4]
  | .uint32 => [4]
  | .int64 => [8]
  | .uint64 => [8]
  | .float32 => [4]
  | .float64 => [8]
  | .complex64 => [4, 4]
  | .complex128 => [8, 8]

/-- Flatten the encoded type into byte contributions without native padding.
An array scales each contribution from its element. Unsupported fields
and elements invalidate the layout even under a zero-length array. -/
private def typeTerms : Layout → Option (List Nat)
  | .scalar width => some [width]
  | .typedScalar kind => some (scalarTerms kind)
  | .array count element => (typeTerms element).map (List.map (count * ·))
  | .structEmpty => some []
  | .structField field tail => do
    let first ← typeTerms field
    let rest ← typeTerms tail
    return first ++ rest
  | .slice .. | .pointer .. | .unsupported | .invalid => none

private theorem sum_scaled (bytes : List Nat) (count : Nat) :
    (bytes.map (count * ·)).sum = count * bytes.sum := by
  induction bytes with
  | nil => simp
  | cons first rest ih => simp [ih, Nat.left_distrib]

private theorem typeSize_terms (layout : Layout) :
    typeSize layout = (typeTerms layout).map List.sum := by
  induction layout with
  | typedScalar kind => cases kind <;> rfl
  | array count element ih =>
    rw [typeSize, typeTerms, ih]
    cases typeTerms element <;> simp [sum_scaled]
  | structField field tail ihField ihTail =>
    rw [typeSize, typeTerms, ihField, ihTail]
    cases typeTerms field <;> cases typeTerms tail <;> simp [List.sum_append]
  | scalar | structEmpty | slice | pointer | unsupported | invalid => rfl

theorem sizeof_layout (layout : Layout) :
    sizeof layout =
      match layout with
      | .invalid => .error "nil type"
      | _ => .ok ((typeTerms layout).map List.sum) := by
  cases layout <;> simp only [sizeof, typeSize_terms]

/-- A top-level slice scales its valid element layout by the dynamic length.
Nested slices remain unsupported in the fixed-size traversal. -/
private def valueTerms : Layout → Option (List Nat)
  | .slice count element => (typeTerms element).map (List.map (count * ·))
  | layout => typeTerms layout

theorem dataSize_layout (layout : Layout) :
    dataSize layout = (valueTerms layout).map List.sum := by
  cases layout with
  | slice count element =>
    rw [dataSize, valueTerms, typeSize_terms]
    cases typeTerms element <;> simp [sum_scaled]
  | scalar | typedScalar | array | structEmpty | structField | pointer | unsupported | invalid =>
    simp only [dataSize, valueTerms, typeSize_terms]

theorem binarySize_layout (layout : Layout) :
    binarySize layout =
      match layout with
      | .pointer true _ => none
      | .pointer false element => (valueTerms element).map List.sum
      | _ => (valueTerms layout).map List.sum := by
  cases layout with
  | pointer null element => cases null <;> simp only [binarySize, dataSize_layout]
  | scalar | typedScalar | array | structEmpty | structField | slice | unsupported | invalid =>
    simp only [binarySize, dataSize_layout]

end GoLean.Encoding.Binary
