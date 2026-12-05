import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Reflect

open GoLean.Unicode.Utf8

structure UnsignedStringConversion where
  bytes : List Nat
  target : Nat
  readOnly : Bool
  addressable : Bool

private def unsignedInputRune (x : Nat) : Int :=
  (Int.ofNat x + 2147483648) % 4294967296 - 2147483648

/-- Go 1.27.0 reflect/value.go:3644–3649 and makeString. Conversion
to rune interprets the low 32 bits as signed. The guard checks the
rune's uint64 image, including sign extension of a negative rune. -/
def cvtUintString (x : Nat) (target : Nat) (readOnly : Bool) : UnsignedStringConversion :=
  let rune := unsignedInputRune x
  let bytes := if rune % 18446744073709551616 = Int.ofNat x then appendRune [] rune
    else [0xef, 0xbf, 0xbd]
  ⟨bytes, target, readOnly, false⟩

private theorem unsignedInputRune_of_valid (x : Nat) (legal : validRune (Int.ofNat x) = true) :
    unsignedInputRune x = Int.ofNat x := by
  have bounds := (validRune_spec (Int.ofNat x)).mp legal
  have nonneg : 0 ≤ Int.ofNat x + 2147483648 := by omega
  have within : Int.ofNat x + 2147483648 < 4294967296 := by omega
  unfold unsignedInputRune
  rw [Int.emod_eq_of_lt nonneg within]
  omega

private theorem rune_mod_uint64_of_valid (r : Int) (legal : validRune r = true) :
    r % 18446744073709551616 = r := by
  have bounds := (validRune_spec r).mp legal
  exact Int.emod_eq_of_lt (by omega) (by omega)

theorem cvtUintString_unicode (x : Nat) (target : Nat) (readOnly : Bool) :
    cvtUintString x target readOnly =
      ⟨GoLean.Strings.encodeRune (if validRune (Int.ofNat x) then x else 0xfffd),
        target, readOnly, false⟩ := by
  by_cases legal : validRune (Int.ofNat x) = true
  · have roundTrip := rune_mod_uint64_of_valid (Int.ofNat x) legal
    unfold cvtUintString
    simp only [unsignedInputRune_of_valid x legal, roundTrip, ite_true, appendRune, legal,
      List.nil_append]
    rfl
  · have invalid : validRune (Int.ofNat x) = false := Bool.eq_false_iff.mpr legal
    by_cases roundTrip : unsignedInputRune x % 18446744073709551616 = Int.ofNat x
    · have invalidRune : validRune (unsignedInputRune x) = false := by
        apply Bool.eq_false_iff.mpr
        intro legalRune
        have same := (rune_mod_uint64_of_valid (unsignedInputRune x) legalRune).symm.trans roundTrip
        exact legal (same ▸ legalRune)
      unfold cvtUintString
      simp only [roundTrip, ite_true, appendRune, invalid, invalidRune, Bool.false_eq_true,
        ite_false, List.nil_append]
      rfl
    · unfold cvtUintString
      simp only [roundTrip, ite_false, invalid, Bool.false_eq_true]
      rfl

end GoLean.Reflect
