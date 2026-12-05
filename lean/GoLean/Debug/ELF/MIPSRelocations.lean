import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- MIPS relocation names, Go 1.27.0 elf.go:2236–2286. -/
private def mipsNames : List (Nat × String) :=
  [(0, "R_MIPS_NONE"), (1, "R_MIPS_16"), (2, "R_MIPS_32"),
   (3, "R_MIPS_REL32"), (4, "R_MIPS_26"), (5, "R_MIPS_HI16"),
   (6, "R_MIPS_LO16"), (7, "R_MIPS_GPREL16"), (8, "R_MIPS_LITERAL"),
   (9, "R_MIPS_GOT16"), (10, "R_MIPS_PC16"), (11, "R_MIPS_CALL16"),
   (12, "R_MIPS_GPREL32"), (16, "R_MIPS_SHIFT5"), (17, "R_MIPS_SHIFT6"),
   (18, "R_MIPS_64"), (19, "R_MIPS_GOT_DISP"), (20, "R_MIPS_GOT_PAGE"),
   (21, "R_MIPS_GOT_OFST"), (22, "R_MIPS_GOT_HI16"), (23, "R_MIPS_GOT_LO16"),
   (24, "R_MIPS_SUB"), (25, "R_MIPS_INSERT_A"), (26, "R_MIPS_INSERT_B"),
   (27, "R_MIPS_DELETE"), (28, "R_MIPS_HIGHER"), (29, "R_MIPS_HIGHEST"),
   (30, "R_MIPS_CALL_HI16"), (31, "R_MIPS_CALL_LO16"), (32, "R_MIPS_SCN_DISP"),
   (33, "R_MIPS_REL16"), (34, "R_MIPS_ADD_IMMEDIATE"), (35, "R_MIPS_PJUMP"),
   (36, "R_MIPS_RELGOT"), (37, "R_MIPS_JALR"), (38, "R_MIPS_TLS_DTPMOD32"),
   (39, "R_MIPS_TLS_DTPREL32"), (40, "R_MIPS_TLS_DTPMOD64"), (41, "R_MIPS_TLS_DTPREL64"),
   (42, "R_MIPS_TLS_GD"), (43, "R_MIPS_TLS_LDM"), (44, "R_MIPS_TLS_DTPREL_HI16"),
   (45, "R_MIPS_TLS_DTPREL_LO16"), (46, "R_MIPS_TLS_GOTTPREL"), (47, "R_MIPS_TLS_TPREL32"),
   (48, "R_MIPS_TLS_TPREL64"), (49, "R_MIPS_TLS_TPREL_HI16"), (50, "R_MIPS_TLS_TPREL_LO16"),
   (248, "R_MIPS_PC32")]

/-- Go 1.27.0 elf.go:2288 and stringName at 3634–3657. -/
def rMIPSString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat mipsNames false

private def coreSuffixes : List String :=
  ["NONE", "16", "32", "REL32", "26", "HI16", "LO16", "GPREL16",
   "LITERAL", "GOT16", "PC16", "CALL16", "GPREL32"]

private def extendedSuffixes : List String :=
  ["SHIFT5", "SHIFT6", "64", "GOT_DISP", "GOT_PAGE", "GOT_OFST",
   "GOT_HI16", "GOT_LO16", "SUB", "INSERT_A", "INSERT_B", "DELETE", "HIGHER", "HIGHEST",
   "CALL_HI16", "CALL_LO16", "SCN_DISP", "REL16", "ADD_IMMEDIATE", "PJUMP", "RELGOT",
   "JALR", "TLS_DTPMOD32", "TLS_DTPREL32", "TLS_DTPMOD64", "TLS_DTPREL64", "TLS_GD",
   "TLS_LDM", "TLS_DTPREL_HI16", "TLS_DTPREL_LO16", "TLS_GOTTPREL", "TLS_TPREL32",
   "TLS_TPREL64", "TLS_TPREL_HI16", "TLS_TPREL_LO16"]

private def mipsSpec (n : Nat) : String :=
  if n ≥ 249 then "R_MIPS_PC32+" ++ toString (n - 248)
  else if n = 248 then "R_MIPS_PC32"
  else if n ≥ 51 then "R_MIPS_TLS_TPREL_LO16+" ++ toString (n - 50)
  else if n ≥ 16 then "R_MIPS_" ++ extendedSuffixes[n - 16]?.getD ""
  else if n ≥ 13 then "R_MIPS_GPREL32+" ++ toString (n - 12)
  else "R_MIPS_" ++ coreSuffixes[n]?.getD ""

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem mipsFormat_low (n : Nat) (h : n < 249) :
    formatEnumName n mipsNames false = mipsSpec n := by
  have checked : ((List.range 249).all fun i =>
      formatEnumName i mipsNames false == mipsSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem mipsFormat_high (n : Nat) (h : n ≥ 249) (goSyntax : Bool) :
    formatEnumName n mipsNames goSyntax =
      (if goSyntax then "elf." else "") ++ mipsSpec n := by
  have bounded : (mipsNames.all fun entry => decide (entry.1 < 249)) = true := by decide
  have miss : mipsNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : mipsNames.reverse.find? (fun entry => entry.1 < n) = some (248, "R_MIPS_PC32") := by
    change ((248, "R_MIPS_PC32") :: mipsNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 248 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, mipsSpec, h, ← String.append_assoc]

theorem rMIPSString_spec (value : Int) :
    rMIPSString value = mipsSpec (value % 4294967296).toNat := by
  unfold rMIPSString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 249
  · exact mipsFormat_low n h
  · simpa using mipsFormat_high n (by omega) false

/-- Go 1.27.0 elf.go:2289 passes true to the shared enum formatter. -/
def rMIPSGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat mipsNames true

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem mipsGoFormat_low (n : Nat) (h : n < 249) :
    formatEnumName n mipsNames true = "elf." ++ mipsSpec n := by
  have checked : ((List.range 249).all fun i =>
      formatEnumName i mipsNames true == "elf." ++ mipsSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rMIPSGoString_spec (value : Int) :
    rMIPSGoString value = "elf." ++ mipsSpec (value % 4294967296).toNat := by
  unfold rMIPSGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 249
  · exact mipsGoFormat_low n h
  · exact mipsFormat_high n (by omega) true

end GoLean.Debug.ELF
