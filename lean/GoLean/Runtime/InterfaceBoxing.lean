namespace GoLean.Runtime.InterfaceBoxing

inductive BoxStorage where
  | static (index offset : Nat)
  | zero
  | allocated
  deriving DecidableEq

structure Box (α : Type) where
  storage : BoxStorage
  value : α
  sharesPayload : Bool := false

structure PointerValue where
  number : Nat
  pointer : Option Nat

/-- Go 1.27.0 runtime/iface.go:352–364, boxed copy of a pointer-bearing value. -/
def convT (v : PointerValue) : Box PointerValue := ⟨.allocated, v, false⟩

theorem convT_value (v : PointerValue) : (convT v).value = v := rfl

/-- Go 1.27.0 runtime/iface.go:366–381, boxed copy of pointer-free words. -/
def convTnoptr (v : Nat × Nat) : Box (Nat × Nat) := ⟨.allocated, v, false⟩

theorem convTnoptr_value (v : Nat × Nat) : (convTnoptr v).value = v := rfl

private def integerBox (v offset : Nat) : Box Nat :=
  ⟨if v < 256 then .static v offset else .allocated, v, false⟩

/-- Go 1.27.0 runtime/iface.go:383–394. -/
def convT16 (bigEndian : Bool) (v : Nat) : Box Nat :=
  integerBox (v % (2 ^ 16)) (if bigEndian then 6 else 0)

theorem convT16_static (byteOrder : Bool) (v : Nat) (h : v < 256) :
    (convT16 byteOrder v).storage = .static v (if byteOrder then 6 else 0) := by
  have width : v < 2^16 := Nat.lt_trans h (by decide)
  simp [convT16, integerBox, Nat.mod_eq_of_lt width, h]

/-- Go 1.27.0 runtime/iface.go:396–407. -/
def convT32 (bigEndian : Bool) (v : Nat) : Box Nat :=
  integerBox (v % (2 ^ 32)) (if bigEndian then 4 else 0)

theorem convT32_static (byteOrder : Bool) (v : Nat) (h : v < 256) :
    (convT32 byteOrder v).storage = .static v (if byteOrder then 4 else 0) := by
  have width : v < 2^32 := Nat.lt_trans h (by decide)
  simp [convT32, integerBox, Nat.mod_eq_of_lt width, h]

/-- Go 1.27.0 runtime/iface.go:418–426. -/
def convT64 (v : Nat) : Box Nat := integerBox (v % (2 ^ 64)) 0

theorem convT64_allocated (v : Nat) (lower : 256 ≤ v) (upper : v < 2^64) :
    (convT64 v).storage = .allocated := by
  simp [convT64, integerBox, Nat.mod_eq_of_lt upper, Nat.not_lt.mpr lower]

/-- Go 1.27.0 runtime/iface.go:437–445. Nonempty values retain the data token. -/
def convTstring (v : List Nat) : Box (List Nat) :=
  ⟨if v.isEmpty then .zero else .allocated, v, !v.isEmpty⟩

theorem convTstring_empty :
    (convTstring []).storage = .zero ∧ (convTstring []).sharesPayload = false := ⟨rfl, rfl⟩

structure SliceValue where
  bytes : List Nat
  capacity : Nat

/-- Go 1.27.0 runtime/iface.go:456–466. The header preserves the backing token. -/
def convTslice (v : Option SliceValue) : Box (Option SliceValue) :=
  ⟨if v.isNone then .zero else .allocated, v, v.isSome⟩

theorem convTslice_nonNil (v : SliceValue) :
    (convTslice (some v)).storage = .allocated ∧ (convTslice (some v)).sharesPayload = true :=
  ⟨rfl, rfl⟩

end GoLean.Runtime.InterfaceBoxing
