import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- S/390 relocation names, Go 1.27.0 elf.go:3234–3296. -/
private def s390Names : List (Nat × String) :=
  [(0, "R_390_NONE"), (1, "R_390_8"), (2, "R_390_12"),
   (3, "R_390_16"), (4, "R_390_32"), (5, "R_390_PC32"),
   (6, "R_390_GOT12"), (7, "R_390_GOT32"), (8, "R_390_PLT32"),
   (9, "R_390_COPY"), (10, "R_390_GLOB_DAT"), (11, "R_390_JMP_SLOT"),
   (12, "R_390_RELATIVE"), (13, "R_390_GOTOFF"), (14, "R_390_GOTPC"),
   (15, "R_390_GOT16"), (16, "R_390_PC16"), (17, "R_390_PC16DBL"),
   (18, "R_390_PLT16DBL"), (19, "R_390_PC32DBL"), (20, "R_390_PLT32DBL"),
   (21, "R_390_GOTPCDBL"), (22, "R_390_64"), (23, "R_390_PC64"),
   (24, "R_390_GOT64"), (25, "R_390_PLT64"), (26, "R_390_GOTENT"),
   (27, "R_390_GOTOFF16"), (28, "R_390_GOTOFF64"), (29, "R_390_GOTPLT12"),
   (30, "R_390_GOTPLT16"), (31, "R_390_GOTPLT32"), (32, "R_390_GOTPLT64"),
   (33, "R_390_GOTPLTENT"), (34, "R_390_GOTPLTOFF16"), (35, "R_390_GOTPLTOFF32"),
   (36, "R_390_GOTPLTOFF64"), (37, "R_390_TLS_LOAD"), (38, "R_390_TLS_GDCALL"),
   (39, "R_390_TLS_LDCALL"), (40, "R_390_TLS_GD32"), (41, "R_390_TLS_GD64"),
   (42, "R_390_TLS_GOTIE12"), (43, "R_390_TLS_GOTIE32"), (44, "R_390_TLS_GOTIE64"),
   (45, "R_390_TLS_LDM32"), (46, "R_390_TLS_LDM64"), (47, "R_390_TLS_IE32"),
   (48, "R_390_TLS_IE64"), (49, "R_390_TLS_IEENT"), (50, "R_390_TLS_LE32"),
   (51, "R_390_TLS_LE64"), (52, "R_390_TLS_LDO32"), (53, "R_390_TLS_LDO64"),
   (54, "R_390_TLS_DTPMOD"), (55, "R_390_TLS_DTPOFF"), (56, "R_390_TLS_TPOFF"),
   (57, "R_390_20"), (58, "R_390_GOT20"), (59, "R_390_GOTPLT20"),
   (60, "R_390_TLS_GOTIE20")]

/-- Go 1.27.0 elf.go:3298 and stringName at 3634–3657. -/
def r390String (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat s390Names false

private def s390SpecSuffixes : List String :=
  ["NONE", "8", "12", "16", "32", "PC32", "GOT12", "GOT32", "PLT32",
   "COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE", "GOTOFF", "GOTPC", "GOT16",
   "PC16", "PC16DBL", "PLT16DBL", "PC32DBL", "PLT32DBL", "GOTPCDBL", "64",
   "PC64", "GOT64", "PLT64", "GOTENT", "GOTOFF16", "GOTOFF64", "GOTPLT12",
   "GOTPLT16", "GOTPLT32", "GOTPLT64", "GOTPLTENT", "GOTPLTOFF16", "GOTPLTOFF32",
   "GOTPLTOFF64", "TLS_LOAD", "TLS_GDCALL", "TLS_LDCALL", "TLS_GD32", "TLS_GD64",
   "TLS_GOTIE12", "TLS_GOTIE32", "TLS_GOTIE64", "TLS_LDM32", "TLS_LDM64",
   "TLS_IE32", "TLS_IE64", "TLS_IEENT", "TLS_LE32", "TLS_LE64", "TLS_LDO32",
   "TLS_LDO64", "TLS_DTPMOD", "TLS_DTPOFF", "TLS_TPOFF", "20", "GOT20", "GOTPLT20",
   "TLS_GOTIE20"]

private def s390Spec (n : Nat) : String :=
  if n ≥ 61 then "R_390_TLS_GOTIE20+" ++ toString (n - 60)
  else "R_390_" ++ s390SpecSuffixes[n]?.getD ""

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem s390Format_low (n : Nat) (h : n < 61) :
    formatEnumName n s390Names false = s390Spec n := by
  have checked : ((List.range 61).all fun i =>
      formatEnumName i s390Names false == s390Spec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem s390Format_high (n : Nat) (h : n ≥ 61) (goSyntax : Bool) :
    formatEnumName n s390Names goSyntax =
      (if goSyntax then "elf." else "") ++ s390Spec n := by
  have bounded : (s390Names.all fun entry => decide (entry.1 < 61)) = true := by decide
  have miss : s390Names.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : s390Names.reverse.find? (fun entry => entry.1 < n) = some (60, "R_390_TLS_GOTIE20") := by
    change ((60, "R_390_TLS_GOTIE20") :: s390Names.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 60 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, s390Spec, h, ← String.append_assoc]

theorem r390String_spec (value : Int) :
    r390String value = s390Spec (value % 4294967296).toNat := by
  unfold r390String
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 61
  · exact s390Format_low n h
  · simpa using s390Format_high n (by omega) false

/-- Go 1.27.0 elf.go:3299 passes true to the shared enum formatter. -/
def r390GoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat s390Names true

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem s390GoFormat_low (n : Nat) (h : n < 61) :
    formatEnumName n s390Names true = "elf." ++ s390Spec n := by
  have checked : ((List.range 61).all fun i =>
      formatEnumName i s390Names true == "elf." ++ s390Spec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem r390GoString_spec (value : Int) :
    r390GoString value = "elf." ++ s390Spec (value % 4294967296).toNat := by
  unfold r390GoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 61
  · exact s390GoFormat_low n h
  · exact s390Format_high n (by omega) true

end GoLean.Debug.ELF
