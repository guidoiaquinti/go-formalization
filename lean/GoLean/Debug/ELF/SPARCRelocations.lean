import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- SPARC relocation names, Go 1.27.0 elf.go:3363–3420. -/
private def sparcNames : List (Nat × String) :=
  [(0, "R_SPARC_NONE"), (1, "R_SPARC_8"), (2, "R_SPARC_16"),
   (3, "R_SPARC_32"), (4, "R_SPARC_DISP8"), (5, "R_SPARC_DISP16"),
   (6, "R_SPARC_DISP32"), (7, "R_SPARC_WDISP30"), (8, "R_SPARC_WDISP22"),
   (9, "R_SPARC_HI22"), (10, "R_SPARC_22"), (11, "R_SPARC_13"),
   (12, "R_SPARC_LO10"), (13, "R_SPARC_GOT10"), (14, "R_SPARC_GOT13"),
   (15, "R_SPARC_GOT22"), (16, "R_SPARC_PC10"), (17, "R_SPARC_PC22"),
   (18, "R_SPARC_WPLT30"), (19, "R_SPARC_COPY"), (20, "R_SPARC_GLOB_DAT"),
   (21, "R_SPARC_JMP_SLOT"), (22, "R_SPARC_RELATIVE"), (23, "R_SPARC_UA32"),
   (24, "R_SPARC_PLT32"), (25, "R_SPARC_HIPLT22"), (26, "R_SPARC_LOPLT10"),
   (27, "R_SPARC_PCPLT32"), (28, "R_SPARC_PCPLT22"), (29, "R_SPARC_PCPLT10"),
   (30, "R_SPARC_10"), (31, "R_SPARC_11"), (32, "R_SPARC_64"),
   (33, "R_SPARC_OLO10"), (34, "R_SPARC_HH22"), (35, "R_SPARC_HM10"),
   (36, "R_SPARC_LM22"), (37, "R_SPARC_PC_HH22"), (38, "R_SPARC_PC_HM10"),
   (39, "R_SPARC_PC_LM22"), (40, "R_SPARC_WDISP16"), (41, "R_SPARC_WDISP19"),
   (42, "R_SPARC_GLOB_JMP"), (43, "R_SPARC_7"), (44, "R_SPARC_5"),
   (45, "R_SPARC_6"), (46, "R_SPARC_DISP64"), (47, "R_SPARC_PLT64"),
   (48, "R_SPARC_HIX22"), (49, "R_SPARC_LOX10"), (50, "R_SPARC_H44"),
   (51, "R_SPARC_M44"), (52, "R_SPARC_L44"), (53, "R_SPARC_REGISTER"),
   (54, "R_SPARC_UA64"), (55, "R_SPARC_UA16")]

/-- Go 1.27.0 elf.go:3422 and stringName at 3634–3657. -/
def rSPARCString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat sparcNames false

private def sparcSpecSuffixes : List String :=
  ["NONE", "8", "16", "32", "DISP8", "DISP16", "DISP32", "WDISP30", "WDISP22",
   "HI22", "22", "13", "LO10", "GOT10", "GOT13", "GOT22", "PC10", "PC22", "WPLT30",
   "COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE", "UA32", "PLT32", "HIPLT22", "LOPLT10",
   "PCPLT32", "PCPLT22", "PCPLT10", "10", "11", "64", "OLO10", "HH22", "HM10", "LM22",
   "PC_HH22", "PC_HM10", "PC_LM22", "WDISP16", "WDISP19", "GLOB_JMP", "7", "5", "6",
   "DISP64", "PLT64", "HIX22", "LOX10", "H44", "M44", "L44", "REGISTER", "UA64", "UA16"]

private def sparcSpec (n : Nat) : String :=
  if n ≥ 56 then "R_SPARC_UA16+" ++ toString (n - 55)
  else "R_SPARC_" ++ sparcSpecSuffixes[n]?.getD ""

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem sparcFormat_low (n : Nat) (h : n < 56) :
    formatEnumName n sparcNames false = sparcSpec n := by
  have checked : ((List.range 56).all fun i =>
      formatEnumName i sparcNames false == sparcSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem sparcFormat_high (n : Nat) (h : n ≥ 56) (goSyntax : Bool) :
    formatEnumName n sparcNames goSyntax =
      (if goSyntax then "elf." else "") ++ sparcSpec n := by
  have bounded : (sparcNames.all fun entry => decide (entry.1 < 56)) = true := by decide
  have miss : sparcNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : sparcNames.reverse.find? (fun entry => entry.1 < n) = some (55, "R_SPARC_UA16") := by
    change ((55, "R_SPARC_UA16") :: sparcNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 55 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, sparcSpec, h, ← String.append_assoc]

theorem rSPARCString_spec (value : Int) :
    rSPARCString value = sparcSpec (value % 4294967296).toNat := by
  unfold rSPARCString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 56
  · exact sparcFormat_low n h
  · simpa using sparcFormat_high n (by omega) false

/-- Go 1.27.0 elf.go:3423 passes true to the shared enum formatter. -/
def rSPARCGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat sparcNames true

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem sparcGoFormat_low (n : Nat) (h : n < 56) :
    formatEnumName n sparcNames true = "elf." ++ sparcSpec n := by
  have checked : ((List.range 56).all fun i =>
      formatEnumName i sparcNames true == "elf." ++ sparcSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rSPARCGoString_spec (value : Int) :
    rSPARCGoString value = "elf." ++ sparcSpec (value % 4294967296).toNat := by
  unfold rSPARCGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 56
  · exact sparcGoFormat_low n h
  · exact sparcFormat_high n (by omega) true

end GoLean.Debug.ELF
