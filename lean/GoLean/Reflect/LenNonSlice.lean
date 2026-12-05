namespace GoLean.Reflect.LenNonSlice

inductive Input where
  | array (length : Nat)
  | channel (queued capacity : Nat)
  | map (entries : Nat)
  | text (bytes : List Nat)
  | pointer (arrayLength : Option Nat)
  | unsupported (kind : Nat)

inductive Failure where
  | pointerToNonArray
  | valueError (method : String) (kind : Nat)
  deriving DecidableEq

/-- Go 1.27.0, src/reflect/value.go:1869–1888. The non-slice
path uses array type length, queued elements, map membership or byte
length, depending on the kind. -/
def lenNonSlice : Input → Except Failure Nat
  | .array length => .ok length
  | .channel queued _ => .ok queued
  | .map entries => .ok entries
  | .text bytes => .ok bytes.length
  | .pointer (some length) => .ok length
  | .pointer none => .error .pointerToNonArray
  | .unsupported kind => .error (.valueError "reflect.Value.Len" kind)

theorem lenNonSlice_array (n : Nat) :
    lenNonSlice (.array n) = .ok n := rfl
theorem lenNonSlice_channel (queued capacity : Nat) :
    lenNonSlice (.channel queued capacity) = .ok queued := rfl
theorem lenNonSlice_map (entries : Nat) :
    lenNonSlice (.map entries) = .ok entries := rfl
theorem lenNonSlice_string (bytes : List Nat) :
    lenNonSlice (.text bytes) = .ok bytes.length := rfl
theorem lenNonSlice_pointer (n : Nat) :
    lenNonSlice (.pointer (some n)) = .ok n := rfl
theorem lenNonSlice_other_pointer :
    lenNonSlice (.pointer none) = .error .pointerToNonArray := rfl
theorem lenNonSlice_kind (kind : Nat) :
    lenNonSlice (.unsupported kind) = .error (.valueError "reflect.Value.Len" kind) := rfl

end GoLean.Reflect.LenNonSlice
