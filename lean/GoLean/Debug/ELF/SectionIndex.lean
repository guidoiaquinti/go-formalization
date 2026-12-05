import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

private def sectionIndexNames : List (Nat × String) :=
  [(0, "SHN_UNDEF"), (0xff00, "SHN_LOPROC"), (0xff20, "SHN_LOOS"),
   (0xfff1, "SHN_ABS"), (0xfff2, "SHN_COMMON"), (0xffff, "SHN_XINDEX")]

/-- Go 1.27.0 elf.go:607–617 and stringName at 3634–3657. -/
def sectionIndexString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat sectionIndexNames false

def sectionIndexGoString (value : Int) : String :=
  formatEnumName (value % (2^32)).toNat sectionIndexNames true

private def sectionIndexSpec (n : Nat) : String :=
  if n > 65535 then "SHN_XINDEX+" ++ toString (n - 65535)
  else if n = 65535 then "SHN_XINDEX"
  else if n > 65522 then "SHN_COMMON+" ++ toString (n - 65522)
  else if n = 65522 then "SHN_COMMON"
  else if n = 65521 then "SHN_ABS"
  else if n > 65312 then "SHN_LOOS+" ++ toString (n - 65312)
  else if n = 65312 then "SHN_LOOS"
  else if n > 65280 then "SHN_LOPROC+" ++ toString (n - 65280)
  else if n = 65280 then "SHN_LOPROC"
  else if n > 0 then "SHN_UNDEF+" ++ toString n
  else "SHN_UNDEF"

private theorem sectionIndexFormat_spec (n : Nat) (goSyntax : Bool) :
    formatEnumName n sectionIndexNames goSyntax =
      (if goSyntax then "elf." else "") ++ sectionIndexSpec n := by
  cases goSyntax <;> simp only [Bool.false_eq_true, ite_false, ite_true]
  all_goals unfold sectionIndexSpec
  all_goals repeat' split
  all_goals
    simp only [formatEnumName, sectionIndexNames, List.find?_cons, List.reverse_cons, List.reverse_nil,
      List.nil_append, List.cons_append, List.find?_nil]
    first
      | have h0 : (0 == n) = true := by simp <;> omega
      | have h0 : (0 == n) = false := by simp <;> omega
    first
      | have h1 : (65280 == n) = true := by simp <;> omega
      | have h1 : (65280 == n) = false := by simp <;> omega
    first
      | have h2 : (65312 == n) = true := by simp <;> omega
      | have h2 : (65312 == n) = false := by simp <;> omega
    first
      | have h3 : (65521 == n) = true := by simp <;> omega
      | have h3 : (65521 == n) = false := by simp <;> omega
    first
      | have h4 : (65522 == n) = true := by simp <;> omega
      | have h4 : (65522 == n) = false := by simp <;> omega
    first
      | have h5 : (65535 == n) = true := by simp <;> omega
      | have h5 : (65535 == n) = false := by simp <;> omega
    first
      | have h6 : decide (0 < n) = true := by simp <;> omega
      | have h6 : decide (0 < n) = false := by simp <;> omega
    first
      | have h7 : decide (65280 < n) = true := by simp <;> omega
      | have h7 : decide (65280 < n) = false := by simp <;> omega
    first
      | have h8 : decide (65312 < n) = true := by simp <;> omega
      | have h8 : decide (65312 < n) = false := by simp <;> omega
    first
      | have h9 : decide (65521 < n) = true := by simp <;> omega
      | have h9 : decide (65521 < n) = false := by simp <;> omega
    first
      | have h10 : decide (65522 < n) = true := by simp <;> omega
      | have h10 : decide (65522 < n) = false := by simp <;> omega
    first
      | have h11 : decide (65535 < n) = true := by simp <;> omega
      | have h11 : decide (65535 < n) = false := by simp <;> omega
    simp [*, ← String.append_assoc]

theorem sectionIndexString_spec (value : Int) :
    sectionIndexString value = sectionIndexSpec (value % 4294967296).toNat :=
  by simpa [sectionIndexString] using sectionIndexFormat_spec (value % 4294967296).toNat false

theorem sectionIndexGoString_spec (value : Int) :
    sectionIndexGoString value = "elf." ++ sectionIndexSpec (value % 4294967296).toNat :=
  sectionIndexFormat_spec _ true

end GoLean.Debug.ELF
