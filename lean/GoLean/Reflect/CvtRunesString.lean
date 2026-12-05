import GoLean.Reflect.CvtIntString

namespace GoLean.Reflect

open GoLean.Unicode.Utf8

/-- Go 1.27.0 reflect/value.go:3663–3665 and makeString. Given a snapshot
of the signed rune sequence, append each rune's UTF-8 bytes in order.
The model projects allocation and flags to type and permission metadata. -/
def cvtRunesString (source : Option (List Int)) (target : Nat) (readOnly : Bool) :
    SignedStringConversion :=
  ⟨(source.getD []).foldl appendRune [], target, readOnly, false⟩

private def runeBytes (r : Int) : List Nat :=
  GoLean.Strings.encodeRune (if validRune r then r.toNat else 0xfffd)

private theorem appendRune_eq (before : List Nat) (r : Int) :
    appendRune before r = before ++ runeBytes r := by
  have chunks := appendRune_spec before r
  calc
    appendRune before r = (appendRune before r).take before.length ++
        (appendRune before r).drop before.length :=
      (List.take_append_drop before.length (appendRune before r)).symm
    _ = before ++ runeBytes r := by rw [chunks.1, chunks.2]; rfl

private theorem append_runes (source : List Int) (before : List Nat) :
    source.foldl appendRune before = before ++ source.flatMap runeBytes := by
  induction source generalizing before with
  | nil => simp
  | cons first rest ih =>
    simp [List.foldl, appendRune_eq, ih, List.append_assoc]

theorem cvtRunesString_ordered (source : List Int) (target : Nat) (readOnly : Bool) :
    cvtRunesString (some source) target readOnly =
      ⟨source.flatMap runeBytes, target, readOnly, false⟩ := by
  simp [cvtRunesString, append_runes]

theorem cvtRunesString_nil (target : Nat) (readOnly : Bool) :
    cvtRunesString none target readOnly = ⟨[], target, readOnly, false⟩ := rfl

end GoLean.Reflect
