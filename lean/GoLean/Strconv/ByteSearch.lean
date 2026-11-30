import GoLean.Internal.Bytealg.ByteIndex

namespace GoLean.Strconv

/-- Go 1.27.0 src/strconv/bytealg.go:12. None represents -1. -/
def index (bytes : List UInt8) (target : UInt8) : Option Nat :=
  Internal.Bytealg.indexByteString bytes target

theorem index_found (bytes : List UInt8) (target : UInt8) (i : Nat) :
    index bytes target = some i ↔
      ∃ hi : i < bytes.length, target = bytes[i] ∧ ∀ j (hj : j < i), target ≠ bytes[j]'(Nat.lt_trans hj hi) :=
  Internal.Bytealg.indexByteString_found bytes target i

theorem index_missing (bytes : List UInt8) (target : UInt8) :
    index bytes target = none ↔ target ∉ bytes :=
  Internal.Bytealg.indexByteString_missing bytes target

/-- Go 1.27.0 src/strconv/quote.go:19. -/
def contains (bytes : List UInt8) (target : UInt8) : Bool :=
  (index bytes target).isSome

theorem contains_spec (bytes : List UInt8) (target : UInt8) :
    contains bytes target = true ↔ target ∈ bytes := by
  unfold contains
  cases h : index bytes target with
  | none => simp [(index_missing bytes target).mp h]
  | some i => exact iff_of_true rfl (List.mem_of_getElem (index_found bytes target i |>.mp h |>.choose_spec.1).symm)

end GoLean.Strconv
