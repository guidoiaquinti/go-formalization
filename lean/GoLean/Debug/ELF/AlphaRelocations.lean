import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- Alpha relocation names, Go 1.27.0 elf.go:1749–1778. -/
private def alphaNames : List (Nat × String) :=
  [(0, "R_ALPHA_NONE"), (1, "R_ALPHA_REFLONG"), (2, "R_ALPHA_REFQUAD"),
   (3, "R_ALPHA_GPREL32"), (4, "R_ALPHA_LITERAL"), (5, "R_ALPHA_LITUSE"),
   (6, "R_ALPHA_GPDISP"), (7, "R_ALPHA_BRADDR"), (8, "R_ALPHA_HINT"),
   (9, "R_ALPHA_SREL16"), (10, "R_ALPHA_SREL32"), (11, "R_ALPHA_SREL64"),
   (12, "R_ALPHA_OP_PUSH"), (13, "R_ALPHA_OP_STORE"), (14, "R_ALPHA_OP_PSUB"),
   (15, "R_ALPHA_OP_PRSHIFT"), (16, "R_ALPHA_GPVALUE"), (17, "R_ALPHA_GPRELHIGH"),
   (18, "R_ALPHA_GPRELLOW"), (19, "R_ALPHA_IMMED_GP_16"), (20, "R_ALPHA_IMMED_GP_HI32"),
   (21, "R_ALPHA_IMMED_SCN_HI32"), (22, "R_ALPHA_IMMED_BR_HI32"), (23, "R_ALPHA_IMMED_LO32"),
   (24, "R_ALPHA_COPY"), (25, "R_ALPHA_GLOB_DAT"), (26, "R_ALPHA_JMP_SLOT"),
   (27, "R_ALPHA_RELATIVE")]

/-- Go 1.27.0 elf.go:1780 and stringName at 3634–3657. -/
def rALPHAString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat alphaNames false

/-- Go 1.27.0 elf.go:1781. Every possible value has a base name. -/
def rALPHAGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat alphaNames true

private def alphaSpecSuffixes : List String :=
  ["NONE", "REFLONG", "REFQUAD", "GPREL32", "LITERAL", "LITUSE", "GPDISP",
   "BRADDR", "HINT", "SREL16", "SREL32", "SREL64", "OP_PUSH", "OP_STORE",
   "OP_PSUB", "OP_PRSHIFT", "GPVALUE", "GPRELHIGH", "GPRELLOW",
   "IMMED_GP_16", "IMMED_GP_HI32", "IMMED_SCN_HI32", "IMMED_BR_HI32", "IMMED_LO32",
   "COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE"]

private def alphaSpec (n : Nat) : String :=
  if n ≥ 28 then "R_ALPHA_RELATIVE+" ++ toString (n - 27)
  else "R_ALPHA_" ++ alphaSpecSuffixes[n]?.getD ""

private theorem alphaFormat_low (n : Nat) (h : n < 28) :
    formatEnumName n alphaNames false = alphaSpec n := by
  have checked : ((List.range 28).all fun i =>
      formatEnumName i alphaNames false == alphaSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem alphaFormat_high (n : Nat) (h : n ≥ 28) (goSyntax : Bool) :
    formatEnumName n alphaNames goSyntax =
      (if goSyntax then "elf." else "") ++ alphaSpec n := by
  have bounded : (alphaNames.all fun entry => decide (entry.1 < 28)) = true := by decide
  have miss : alphaNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : alphaNames.reverse.find? (fun entry => entry.1 < n) = some (27, "R_ALPHA_RELATIVE") := by
    change ((27, "R_ALPHA_RELATIVE") :: alphaNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 27 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, alphaSpec, h, ← String.append_assoc]

theorem rALPHAString_spec (value : Int) :
    rALPHAString value = alphaSpec (value % 4294967296).toNat := by
  unfold rALPHAString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 28
  · exact alphaFormat_low n h
  · simpa using alphaFormat_high n (by omega) false

private theorem alphaGoFormat_low (n : Nat) (h : n < 28) :
    formatEnumName n alphaNames true = "elf." ++ alphaSpec n := by
  have checked : ((List.range 28).all fun i =>
      formatEnumName i alphaNames true == "elf." ++ alphaSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rALPHAGoString_spec (value : Int) :
    rALPHAGoString value = "elf." ++ alphaSpec (value % 4294967296).toNat := by
  unfold rALPHAGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 28
  · exact alphaGoFormat_low n h
  · exact alphaFormat_high n (by omega) true

end GoLean.Debug.ELF
