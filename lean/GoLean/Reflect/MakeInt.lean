import GoLean.Reflect.ValueAccessors

namespace GoLean.Reflect

structure MadeInt where
  word : Nat
  target : Nat
  flags : Nat

private def truncateIntWord (size bits : Nat) : Nat :=
  match size with
  | 1 => bits % 256
  | 2 => bits % 65536
  | 4 => bits % 4294967296
  | 8 => bits % 18446744073709551616
  | _ => 0

/-- Go 1.27.0 reflect/value.go:3510–3523, for local integer types.
Size selects the stored unsigned word, which the Int or Uint accessor
reads at the destination width. Flags contain the kind, indirect storage, and
the normalized permission. -/
def makeInt (readOnly : Bool) (bits size kind target : Nat) : MadeInt :=
  let permission := if readOnly then 32 else 0
  ⟨truncateIntWord size bits, target, permission ||| 128 ||| kind⟩

theorem makeInt_word (readOnly : Bool) (bits size kind target : Nat)
    (supported : size = 1 ∨ size = 2 ∨ size = 4 ∨ size = 8) :
    (makeInt readOnly bits size kind target).word = bits % 2^(8 * size) := by
  rcases supported with rfl | rfl | rfl | rfl <;> rfl

theorem makeInt_flags (readOnly : Bool) (bits size kind target : Nat)
    (integerKind : 2 ≤ kind ∧ kind ≤ 12) :
    (makeInt readOnly bits size kind target).target = target ∧
      (makeInt readOnly bits size kind target).flags = kind + (if readOnly then 160 else 128) := by
  have casesKind : kind = 2 ∨ kind = 3 ∨ kind = 4 ∨ kind = 5 ∨ kind = 6 ∨ kind = 7 ∨
      kind = 8 ∨ kind = 9 ∨ kind = 10 ∨ kind = 11 ∨ kind = 12 := by omega
  cases readOnly <;> rcases casesKind with rfl | rfl | rfl | rfl | rfl | rfl | rfl | rfl | rfl | rfl | rfl <;>
    exact ⟨rfl, rfl⟩

theorem makeInt_read (readOnly : Bool) (bits size kind target : Nat)
    (supported : size = 1 ∨ size = 2 ∨ size = 4 ∨ size = 8)
    (signedKind : valueCanInt kind = true) :
    valueInt kind (8 * size) (makeInt readOnly bits size kind target).word =
      let residue := bits % 2^(8 * size)
      some (if residue < 2^(8 * size - 1) then Int.ofNat residue else
        Int.ofNat residue - Int.ofNat (2^(8 * size))) := by
  rw [makeInt_word readOnly bits size kind target supported]
  unfold valueInt
  rw [ite_eq_left signedKind]
  change some (if 2^(8 * size - 1) ≤ bits % 2^(8 * size) % 2^(8 * size) then
      Int.ofNat (bits % 2^(8 * size) % 2^(8 * size)) - Int.ofNat (2^(8 * size))
    else Int.ofNat (bits % 2^(8 * size) % 2^(8 * size))) = _
  rw [Nat.mod_mod]
  by_cases fits : bits % 2^(8 * size) < 2^(8 * size - 1)
  · simp [fits, Nat.not_le.mpr fits]
  · simp [fits, Nat.le_of_not_gt fits]

theorem makeInt_read_unsigned (readOnly : Bool) (bits size kind target : Nat)
    (supported : size = 1 ∨ size = 2 ∨ size = 4 ∨ size = 8)
    (unsignedKind : valueCanUint kind = true) :
    valueUint kind (8 * size) (makeInt readOnly bits size kind target).word =
      some (bits % 2^(8 * size)) := by
  rw [makeInt_word readOnly bits size kind target supported]
  simp [valueUint, unsignedKind]

end GoLean.Reflect
