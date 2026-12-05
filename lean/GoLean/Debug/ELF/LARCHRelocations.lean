import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- LoongArch relocation names, Go 1.27.0 elf.go:2414–2532. -/
private def larchNames : List (Nat × String) :=
  [(0, "R_LARCH_NONE"), (1, "R_LARCH_32"), (2, "R_LARCH_64"),
   (3, "R_LARCH_RELATIVE"), (4, "R_LARCH_COPY"), (5, "R_LARCH_JUMP_SLOT"),
   (6, "R_LARCH_TLS_DTPMOD32"), (7, "R_LARCH_TLS_DTPMOD64"), (8, "R_LARCH_TLS_DTPREL32"),
   (9, "R_LARCH_TLS_DTPREL64"), (10, "R_LARCH_TLS_TPREL32"), (11, "R_LARCH_TLS_TPREL64"),
   (12, "R_LARCH_IRELATIVE"), (13, "R_LARCH_TLS_DESC32"), (14, "R_LARCH_TLS_DESC64"),
   (20, "R_LARCH_MARK_LA"), (21, "R_LARCH_MARK_PCREL"), (22, "R_LARCH_SOP_PUSH_PCREL"),
   (23, "R_LARCH_SOP_PUSH_ABSOLUTE"), (24, "R_LARCH_SOP_PUSH_DUP"), (25, "R_LARCH_SOP_PUSH_GPREL"),
   (26, "R_LARCH_SOP_PUSH_TLS_TPREL"), (27, "R_LARCH_SOP_PUSH_TLS_GOT"), (28, "R_LARCH_SOP_PUSH_TLS_GD"),
   (29, "R_LARCH_SOP_PUSH_PLT_PCREL"), (30, "R_LARCH_SOP_ASSERT"), (31, "R_LARCH_SOP_NOT"),
   (32, "R_LARCH_SOP_SUB"), (33, "R_LARCH_SOP_SL"), (34, "R_LARCH_SOP_SR"),
   (35, "R_LARCH_SOP_ADD"), (36, "R_LARCH_SOP_AND"), (37, "R_LARCH_SOP_IF_ELSE"),
   (38, "R_LARCH_SOP_POP_32_S_10_5"), (39, "R_LARCH_SOP_POP_32_U_10_12"), (40, "R_LARCH_SOP_POP_32_S_10_12"),
   (41, "R_LARCH_SOP_POP_32_S_10_16"), (42, "R_LARCH_SOP_POP_32_S_10_16_S2"), (43, "R_LARCH_SOP_POP_32_S_5_20"),
   (44, "R_LARCH_SOP_POP_32_S_0_5_10_16_S2"), (45, "R_LARCH_SOP_POP_32_S_0_10_10_16_S2"), (46, "R_LARCH_SOP_POP_32_U"),
   (47, "R_LARCH_ADD8"), (48, "R_LARCH_ADD16"), (49, "R_LARCH_ADD24"),
   (50, "R_LARCH_ADD32"), (51, "R_LARCH_ADD64"), (52, "R_LARCH_SUB8"),
   (53, "R_LARCH_SUB16"), (54, "R_LARCH_SUB24"), (55, "R_LARCH_SUB32"),
   (56, "R_LARCH_SUB64"), (57, "R_LARCH_GNU_VTINHERIT"), (58, "R_LARCH_GNU_VTENTRY"),
   (64, "R_LARCH_B16"), (65, "R_LARCH_B21"), (66, "R_LARCH_B26"),
   (67, "R_LARCH_ABS_HI20"), (68, "R_LARCH_ABS_LO12"), (69, "R_LARCH_ABS64_LO20"),
   (70, "R_LARCH_ABS64_HI12"), (71, "R_LARCH_PCALA_HI20"), (72, "R_LARCH_PCALA_LO12"),
   (73, "R_LARCH_PCALA64_LO20"), (74, "R_LARCH_PCALA64_HI12"), (75, "R_LARCH_GOT_PC_HI20"),
   (76, "R_LARCH_GOT_PC_LO12"), (77, "R_LARCH_GOT64_PC_LO20"), (78, "R_LARCH_GOT64_PC_HI12"),
   (79, "R_LARCH_GOT_HI20"), (80, "R_LARCH_GOT_LO12"), (81, "R_LARCH_GOT64_LO20"),
   (82, "R_LARCH_GOT64_HI12"), (83, "R_LARCH_TLS_LE_HI20"), (84, "R_LARCH_TLS_LE_LO12"),
   (85, "R_LARCH_TLS_LE64_LO20"), (86, "R_LARCH_TLS_LE64_HI12"), (87, "R_LARCH_TLS_IE_PC_HI20"),
   (88, "R_LARCH_TLS_IE_PC_LO12"), (89, "R_LARCH_TLS_IE64_PC_LO20"), (90, "R_LARCH_TLS_IE64_PC_HI12"),
   (91, "R_LARCH_TLS_IE_HI20"), (92, "R_LARCH_TLS_IE_LO12"), (93, "R_LARCH_TLS_IE64_LO20"),
   (94, "R_LARCH_TLS_IE64_HI12"), (95, "R_LARCH_TLS_LD_PC_HI20"), (96, "R_LARCH_TLS_LD_HI20"),
   (97, "R_LARCH_TLS_GD_PC_HI20"), (98, "R_LARCH_TLS_GD_HI20"), (99, "R_LARCH_32_PCREL"),
   (100, "R_LARCH_RELAX"), (101, "R_LARCH_DELETE"), (102, "R_LARCH_ALIGN"),
   (103, "R_LARCH_PCREL20_S2"), (104, "R_LARCH_CFA"), (105, "R_LARCH_ADD6"),
   (106, "R_LARCH_SUB6"), (107, "R_LARCH_ADD_ULEB128"), (108, "R_LARCH_SUB_ULEB128"),
   (109, "R_LARCH_64_PCREL"), (110, "R_LARCH_CALL36"), (111, "R_LARCH_TLS_DESC_PC_HI20"),
   (112, "R_LARCH_TLS_DESC_PC_LO12"), (113, "R_LARCH_TLS_DESC64_PC_LO20"), (114, "R_LARCH_TLS_DESC64_PC_HI12"),
   (115, "R_LARCH_TLS_DESC_HI20"), (116, "R_LARCH_TLS_DESC_LO12"), (117, "R_LARCH_TLS_DESC64_LO20"),
   (118, "R_LARCH_TLS_DESC64_HI12"), (119, "R_LARCH_TLS_DESC_LD"), (120, "R_LARCH_TLS_DESC_CALL"),
   (121, "R_LARCH_TLS_LE_HI20_R"), (122, "R_LARCH_TLS_LE_ADD_R"), (123, "R_LARCH_TLS_LE_LO12_R"),
   (124, "R_LARCH_TLS_LD_PCREL20_S2"), (125, "R_LARCH_TLS_GD_PCREL20_S2"), (126, "R_LARCH_TLS_DESC_PCREL20_S2")]

/-- Go 1.27.0 elf.go:2534 and stringName at 3634–3657. -/
def rLARCHString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat larchNames false

private def coreSuffixes : List String :=
  ["NONE", "32", "64", "RELATIVE", "COPY", "JUMP_SLOT", "TLS_DTPMOD32",
   "TLS_DTPMOD64", "TLS_DTPREL32", "TLS_DTPREL64", "TLS_TPREL32", "TLS_TPREL64",
   "IRELATIVE", "TLS_DESC32", "TLS_DESC64"]

private def operatorsSuffixes : List String :=
  ["MARK_LA", "MARK_PCREL", "SOP_PUSH_PCREL", "SOP_PUSH_ABSOLUTE", "SOP_PUSH_DUP",
   "SOP_PUSH_GPREL", "SOP_PUSH_TLS_TPREL", "SOP_PUSH_TLS_GOT", "SOP_PUSH_TLS_GD",
   "SOP_PUSH_PLT_PCREL", "SOP_ASSERT", "SOP_NOT", "SOP_SUB", "SOP_SL", "SOP_SR", "SOP_ADD",
   "SOP_AND", "SOP_IF_ELSE", "SOP_POP_32_S_10_5", "SOP_POP_32_U_10_12", "SOP_POP_32_S_10_12",
   "SOP_POP_32_S_10_16", "SOP_POP_32_S_10_16_S2", "SOP_POP_32_S_5_20",
   "SOP_POP_32_S_0_5_10_16_S2", "SOP_POP_32_S_0_10_10_16_S2", "SOP_POP_32_U",
   "ADD8", "ADD16", "ADD24", "ADD32", "ADD64", "SUB8", "SUB16", "SUB24", "SUB32", "SUB64",
   "GNU_VTINHERIT", "GNU_VTENTRY"]

private def extendedSuffixes : List String :=
  ["B16", "B21", "B26", "ABS_HI20", "ABS_LO12", "ABS64_LO20", "ABS64_HI12",
   "PCALA_HI20", "PCALA_LO12", "PCALA64_LO20", "PCALA64_HI12", "GOT_PC_HI20", "GOT_PC_LO12",
   "GOT64_PC_LO20", "GOT64_PC_HI12", "GOT_HI20", "GOT_LO12", "GOT64_LO20", "GOT64_HI12",
   "TLS_LE_HI20", "TLS_LE_LO12", "TLS_LE64_LO20", "TLS_LE64_HI12", "TLS_IE_PC_HI20",
   "TLS_IE_PC_LO12", "TLS_IE64_PC_LO20", "TLS_IE64_PC_HI12", "TLS_IE_HI20", "TLS_IE_LO12",
   "TLS_IE64_LO20", "TLS_IE64_HI12", "TLS_LD_PC_HI20", "TLS_LD_HI20", "TLS_GD_PC_HI20",
   "TLS_GD_HI20", "32_PCREL", "RELAX", "DELETE", "ALIGN", "PCREL20_S2", "CFA", "ADD6",
   "SUB6", "ADD_ULEB128", "SUB_ULEB128", "64_PCREL", "CALL36", "TLS_DESC_PC_HI20",
   "TLS_DESC_PC_LO12", "TLS_DESC64_PC_LO20", "TLS_DESC64_PC_HI12", "TLS_DESC_HI20",
   "TLS_DESC_LO12", "TLS_DESC64_LO20", "TLS_DESC64_HI12", "TLS_DESC_LD", "TLS_DESC_CALL",
   "TLS_LE_HI20_R", "TLS_LE_ADD_R", "TLS_LE_LO12_R", "TLS_LD_PCREL20_S2", "TLS_GD_PCREL20_S2",
   "TLS_DESC_PCREL20_S2"]

private def larchSpec (n : Nat) : String :=
  if n ≥ 127 then "R_LARCH_TLS_DESC_PCREL20_S2+" ++ toString (n - 126)
  else if n ≥ 64 then "R_LARCH_" ++ extendedSuffixes[n - 64]?.getD ""
  else if n ≥ 59 then "R_LARCH_GNU_VTENTRY+" ++ toString (n - 58)
  else if n ≥ 20 then "R_LARCH_" ++ operatorsSuffixes[n - 20]?.getD ""
  else if n ≥ 15 then "R_LARCH_TLS_DESC64+" ++ toString (n - 14)
  else "R_LARCH_" ++ coreSuffixes[n]?.getD ""

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem larchFormat_low (n : Nat) (h : n < 127) :
    formatEnumName n larchNames false = larchSpec n := by
  have checked : ((List.range 127).all fun i =>
      formatEnumName i larchNames false == larchSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem larchFormat_high (n : Nat) (h : n ≥ 127) (goSyntax : Bool) :
    formatEnumName n larchNames goSyntax =
      (if goSyntax then "elf." else "") ++ larchSpec n := by
  have bounded : (larchNames.all fun entry => decide (entry.1 < 127)) = true := by decide
  have miss : larchNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : larchNames.reverse.find? (fun entry => entry.1 < n) = some (126, "R_LARCH_TLS_DESC_PCREL20_S2") := by
    change ((126, "R_LARCH_TLS_DESC_PCREL20_S2") :: larchNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 126 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, larchSpec, h, ← String.append_assoc]

theorem rLARCHString_spec (value : Int) :
    rLARCHString value = larchSpec (value % 4294967296).toNat := by
  unfold rLARCHString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 127
  · exact larchFormat_low n h
  · simpa using larchFormat_high n (by omega) false

/-- Go 1.27.0 elf.go:2535 passes true to the shared enum formatter. -/
def rLARCHGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat larchNames true

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem larchGoFormat_low (n : Nat) (h : n < 127) :
    formatEnumName n larchNames true = "elf." ++ larchSpec n := by
  have checked : ((List.range 127).all fun i =>
      formatEnumName i larchNames true == "elf." ++ larchSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rLARCHGoString_spec (value : Int) :
    rLARCHGoString value = "elf." ++ larchSpec (value % 4294967296).toNat := by
  unfold rLARCHGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 127
  · exact larchGoFormat_low n h
  · exact larchFormat_high n (by omega) true

end GoLean.Debug.ELF
