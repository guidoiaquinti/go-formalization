namespace GoLean.Reflect.CapNonSlice

structure Input where
  kind : Nat
  length : Nat
  capacity : Nat
  pointerToArray : Bool

inductive Failure where
  | pointerToNonArray
  | valueError (method : String) (kind : Nat)
  deriving DecidableEq

/-- Go 1.27.0, src/reflect/value.go:1163–1177. Array cases
use the type length, whereas channels use the allocation capacity.
The exact helper has no slice fast path. -/
def capNonSlice (v : Input) : Except Failure Nat :=
  match v.kind with
  | 17 => .ok v.length
  | 18 => .ok v.capacity
  | 22 => if v.pointerToArray then .ok v.length else .error .pointerToNonArray
  | _ => .error (.valueError "reflect.Value.Cap" v.kind)

theorem capNonSlice_array (n capacity : Nat) (pointer : Bool) :
    capNonSlice ⟨17, n, capacity, pointer⟩ = .ok n := rfl

theorem capNonSlice_channel (occupancy capacity : Nat) (pointer : Bool) :
    capNonSlice ⟨18, occupancy, capacity, pointer⟩ = .ok capacity := rfl

theorem capNonSlice_array_pointer (n capacity : Nat) :
    capNonSlice ⟨22, n, capacity, true⟩ = .ok n := rfl

theorem capNonSlice_other_pointer (n capacity : Nat) :
    capNonSlice ⟨22, n, capacity, false⟩ = .error .pointerToNonArray := rfl

theorem capNonSlice_slice (n capacity : Nat) (pointer : Bool) :
    capNonSlice ⟨23, n, capacity, pointer⟩ = .error (.valueError "reflect.Value.Cap" 23) := rfl

theorem capNonSlice_other_kind (kind n capacity : Nat) (pointer : Bool)
    (array : kind ≠ 17) (channel : kind ≠ 18) (ptr : kind ≠ 22) :
    capNonSlice ⟨kind, n, capacity, pointer⟩ = .error (.valueError "reflect.Value.Cap" kind) := by
  simp [capNonSlice]

end GoLean.Reflect.CapNonSlice
