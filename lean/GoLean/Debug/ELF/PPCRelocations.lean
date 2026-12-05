import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- PowerPC relocation names, Go 1.27.0 elf.go:2625–2703. -/
private def ppcNames : List (Nat × String) :=
  [(0, "R_PPC_NONE"), (1, "R_PPC_ADDR32"), (2, "R_PPC_ADDR24"),
   (3, "R_PPC_ADDR16"), (4, "R_PPC_ADDR16_LO"), (5, "R_PPC_ADDR16_HI"),
   (6, "R_PPC_ADDR16_HA"), (7, "R_PPC_ADDR14"), (8, "R_PPC_ADDR14_BRTAKEN"),
   (9, "R_PPC_ADDR14_BRNTAKEN"), (10, "R_PPC_REL24"), (11, "R_PPC_REL14"),
   (12, "R_PPC_REL14_BRTAKEN"), (13, "R_PPC_REL14_BRNTAKEN"), (14, "R_PPC_GOT16"),
   (15, "R_PPC_GOT16_LO"), (16, "R_PPC_GOT16_HI"), (17, "R_PPC_GOT16_HA"),
   (18, "R_PPC_PLTREL24"), (19, "R_PPC_COPY"), (20, "R_PPC_GLOB_DAT"),
   (21, "R_PPC_JMP_SLOT"), (22, "R_PPC_RELATIVE"), (23, "R_PPC_LOCAL24PC"),
   (24, "R_PPC_UADDR32"), (25, "R_PPC_UADDR16"), (26, "R_PPC_REL32"),
   (27, "R_PPC_PLT32"), (28, "R_PPC_PLTREL32"), (29, "R_PPC_PLT16_LO"),
   (30, "R_PPC_PLT16_HI"), (31, "R_PPC_PLT16_HA"), (32, "R_PPC_SDAREL16"),
   (33, "R_PPC_SECTOFF"), (34, "R_PPC_SECTOFF_LO"), (35, "R_PPC_SECTOFF_HI"),
   (36, "R_PPC_SECTOFF_HA"), (67, "R_PPC_TLS"), (68, "R_PPC_DTPMOD32"),
   (69, "R_PPC_TPREL16"), (70, "R_PPC_TPREL16_LO"), (71, "R_PPC_TPREL16_HI"),
   (72, "R_PPC_TPREL16_HA"), (73, "R_PPC_TPREL32"), (74, "R_PPC_DTPREL16"),
   (75, "R_PPC_DTPREL16_LO"), (76, "R_PPC_DTPREL16_HI"), (77, "R_PPC_DTPREL16_HA"),
   (78, "R_PPC_DTPREL32"), (79, "R_PPC_GOT_TLSGD16"), (80, "R_PPC_GOT_TLSGD16_LO"),
   (81, "R_PPC_GOT_TLSGD16_HI"), (82, "R_PPC_GOT_TLSGD16_HA"), (83, "R_PPC_GOT_TLSLD16"),
   (84, "R_PPC_GOT_TLSLD16_LO"), (85, "R_PPC_GOT_TLSLD16_HI"), (86, "R_PPC_GOT_TLSLD16_HA"),
   (87, "R_PPC_GOT_TPREL16"), (88, "R_PPC_GOT_TPREL16_LO"), (89, "R_PPC_GOT_TPREL16_HI"),
   (90, "R_PPC_GOT_TPREL16_HA"), (101, "R_PPC_EMB_NADDR32"), (102, "R_PPC_EMB_NADDR16"),
   (103, "R_PPC_EMB_NADDR16_LO"), (104, "R_PPC_EMB_NADDR16_HI"), (105, "R_PPC_EMB_NADDR16_HA"),
   (106, "R_PPC_EMB_SDAI16"), (107, "R_PPC_EMB_SDA2I16"), (108, "R_PPC_EMB_SDA2REL"),
   (109, "R_PPC_EMB_SDA21"), (110, "R_PPC_EMB_MRKREF"), (111, "R_PPC_EMB_RELSEC16"),
   (112, "R_PPC_EMB_RELST_LO"), (113, "R_PPC_EMB_RELST_HI"), (114, "R_PPC_EMB_RELST_HA"),
   (115, "R_PPC_EMB_BIT_FLD"), (116, "R_PPC_EMB_RELSDA")]

/-- Go 1.27.0 elf.go:2705 and stringName at 3634–3657. -/
def rPPCString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat ppcNames false

private def coreSuffixes : List String :=
  ["NONE", "ADDR32", "ADDR24", "ADDR16", "ADDR16_LO", "ADDR16_HI", "ADDR16_HA",
   "ADDR14", "ADDR14_BRTAKEN", "ADDR14_BRNTAKEN", "REL24", "REL14", "REL14_BRTAKEN",
   "REL14_BRNTAKEN", "GOT16", "GOT16_LO", "GOT16_HI", "GOT16_HA", "PLTREL24", "COPY",
   "GLOB_DAT", "JMP_SLOT", "RELATIVE", "LOCAL24PC", "UADDR32", "UADDR16", "REL32",
   "PLT32", "PLTREL32", "PLT16_LO", "PLT16_HI", "PLT16_HA", "SDAREL16", "SECTOFF",
   "SECTOFF_LO", "SECTOFF_HI", "SECTOFF_HA"]

private def tlsSuffixes : List String :=
  ["TLS", "DTPMOD32", "TPREL16", "TPREL16_LO", "TPREL16_HI", "TPREL16_HA", "TPREL32",
   "DTPREL16", "DTPREL16_LO", "DTPREL16_HI", "DTPREL16_HA", "DTPREL32",
   "GOT_TLSGD16", "GOT_TLSGD16_LO", "GOT_TLSGD16_HI", "GOT_TLSGD16_HA", "GOT_TLSLD16",
   "GOT_TLSLD16_LO", "GOT_TLSLD16_HI", "GOT_TLSLD16_HA",
   "GOT_TPREL16", "GOT_TPREL16_LO", "GOT_TPREL16_HI", "GOT_TPREL16_HA"]

private def embeddedSuffixes : List String :=
  ["EMB_NADDR32", "EMB_NADDR16", "EMB_NADDR16_LO", "EMB_NADDR16_HI", "EMB_NADDR16_HA",
   "EMB_SDAI16", "EMB_SDA2I16", "EMB_SDA2REL", "EMB_SDA21", "EMB_MRKREF",
   "EMB_RELSEC16", "EMB_RELST_LO", "EMB_RELST_HI", "EMB_RELST_HA", "EMB_BIT_FLD", "EMB_RELSDA"]

private def ppcSpec (n : Nat) : String :=
  if n ≥ 117 then "R_PPC_EMB_RELSDA+" ++ toString (n - 116)
  else if n ≥ 101 then "R_PPC_" ++ embeddedSuffixes[n - 101]?.getD ""
  else if n ≥ 91 then "R_PPC_GOT_TPREL16_HA+" ++ toString (n - 90)
  else if n ≥ 67 then "R_PPC_" ++ tlsSuffixes[n - 67]?.getD ""
  else if n ≥ 37 then "R_PPC_SECTOFF_HA+" ++ toString (n - 36)
  else "R_PPC_" ++ coreSuffixes[n]?.getD ""

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem ppcFormat_low (n : Nat) (h : n < 117) :
    formatEnumName n ppcNames false = ppcSpec n := by
  have checked : ((List.range 117).all fun i =>
      formatEnumName i ppcNames false == ppcSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem ppcFormat_high (n : Nat) (h : n ≥ 117) (goSyntax : Bool) :
    formatEnumName n ppcNames goSyntax =
      (if goSyntax then "elf." else "") ++ ppcSpec n := by
  have bounded : (ppcNames.all fun entry => decide (entry.1 < 117)) = true := by decide
  have miss : ppcNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : ppcNames.reverse.find? (fun entry => entry.1 < n) = some (116, "R_PPC_EMB_RELSDA") := by
    change ((116, "R_PPC_EMB_RELSDA") :: ppcNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 116 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, ppcSpec, h, ← String.append_assoc]

theorem rPPCString_spec (value : Int) :
    rPPCString value = ppcSpec (value % 4294967296).toNat := by
  unfold rPPCString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 117
  · exact ppcFormat_low n h
  · simpa using ppcFormat_high n (by omega) false

/-- Go 1.27.0 elf.go:2706 passes true to the shared enum formatter. -/
def rPPCGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat ppcNames true

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem ppcGoFormat_low (n : Nat) (h : n < 117) :
    formatEnumName n ppcNames true = "elf." ++ ppcSpec n := by
  have checked : ((List.range 117).all fun i =>
      formatEnumName i ppcNames true == "elf." ++ ppcSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rPPCGoString_spec (value : Int) :
    rPPCGoString value = "elf." ++ ppcSpec (value % 4294967296).toNat := by
  unfold rPPCGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 117
  · exact ppcGoFormat_low n h
  · exact ppcFormat_high n (by omega) true

end GoLean.Debug.ELF
