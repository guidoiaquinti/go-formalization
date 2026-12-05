import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Reflect

open GoLean.Unicode.Utf8

structure SignedStringConversion where
  bytes : List Nat
  target : Nat
  readOnly : Bool
  addressable : Bool

private def signedRune (x : Int) : Int :=
  (x + 2147483648) % 4294967296 - 2147483648

/-- Go 1.27.0 reflect/value.go:3635–3640 and makeString. Test the
signed int32 round trip before converting the rune. The target token
stands for the exact requested string type, and readOnly projects flag.ro. -/
def cvtIntString (x : Int) (target : Nat) (readOnly : Bool) : SignedStringConversion :=
  let rune := signedRune x
  let bytes := if rune = x then appendRune [] rune else [0xef, 0xbf, 0xbd]
  ⟨bytes, target, readOnly, false⟩

private theorem signedRune_of_valid (x : Int) (legal : validRune x = true) :
    signedRune x = x := by
  have bounds := (validRune_spec x).mp legal
  have nonneg : 0 ≤ x + 2147483648 := by omega
  have within : x + 2147483648 < 4294967296 := by omega
  unfold signedRune
  rw [Int.emod_eq_of_lt nonneg within]
  omega

/-- The result contains one UTF-8 scalar, or the replacement character
for every non-scalar integer. It keeps type identity and read-only state
while dropping addressability. -/
theorem cvtIntString_unicode (x : Int) (target : Nat) (readOnly : Bool) :
    cvtIntString x target readOnly =
      ⟨GoLean.Strings.encodeRune (if validRune x then x.toNat else 0xfffd),
        target, readOnly, false⟩ := by
  by_cases legal : validRune x = true
  · simp [cvtIntString, signedRune_of_valid x legal, appendRune, legal]
  · have invalid : validRune x = false := Bool.eq_false_iff.mpr legal
    by_cases roundTrip : signedRune x = x
    · simp [cvtIntString, roundTrip, appendRune, invalid]
      rfl
    · simp [cvtIntString, roundTrip, invalid]
      rfl

end GoLean.Reflect
