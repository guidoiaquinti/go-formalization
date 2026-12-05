import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- Pinned ARM relocation name table, Go 1.27.0 elf.go:1933–2078. -/
private def armNames : List (Nat × String) :=
  [(0, "R_ARM_NONE"), (1, "R_ARM_PC24"), (2, "R_ARM_ABS32"),
   (3, "R_ARM_REL32"), (4, "R_ARM_PC13"), (5, "R_ARM_ABS16"),
   (6, "R_ARM_ABS12"), (7, "R_ARM_THM_ABS5"), (8, "R_ARM_ABS8"),
   (9, "R_ARM_SBREL32"), (10, "R_ARM_THM_PC22"), (11, "R_ARM_THM_PC8"),
   (12, "R_ARM_AMP_VCALL9"), (13, "R_ARM_SWI24"), (14, "R_ARM_THM_SWI8"),
   (15, "R_ARM_XPC25"), (16, "R_ARM_THM_XPC22"), (17, "R_ARM_TLS_DTPMOD32"),
   (18, "R_ARM_TLS_DTPOFF32"), (19, "R_ARM_TLS_TPOFF32"), (20, "R_ARM_COPY"),
   (21, "R_ARM_GLOB_DAT"), (22, "R_ARM_JUMP_SLOT"), (23, "R_ARM_RELATIVE"),
   (24, "R_ARM_GOTOFF"), (25, "R_ARM_GOTPC"), (26, "R_ARM_GOT32"),
   (27, "R_ARM_PLT32"), (28, "R_ARM_CALL"), (29, "R_ARM_JUMP24"),
   (30, "R_ARM_THM_JUMP24"), (31, "R_ARM_BASE_ABS"), (32, "R_ARM_ALU_PCREL_7_0"),
   (33, "R_ARM_ALU_PCREL_15_8"), (34, "R_ARM_ALU_PCREL_23_15"), (35, "R_ARM_LDR_SBREL_11_10_NC"),
   (36, "R_ARM_ALU_SBREL_19_12_NC"), (37, "R_ARM_ALU_SBREL_27_20_CK"), (38, "R_ARM_TARGET1"),
   (39, "R_ARM_SBREL31"), (40, "R_ARM_V4BX"), (41, "R_ARM_TARGET2"),
   (42, "R_ARM_PREL31"), (43, "R_ARM_MOVW_ABS_NC"), (44, "R_ARM_MOVT_ABS"),
   (45, "R_ARM_MOVW_PREL_NC"), (46, "R_ARM_MOVT_PREL"), (47, "R_ARM_THM_MOVW_ABS_NC"),
   (48, "R_ARM_THM_MOVT_ABS"), (49, "R_ARM_THM_MOVW_PREL_NC"), (50, "R_ARM_THM_MOVT_PREL"),
   (51, "R_ARM_THM_JUMP19"), (52, "R_ARM_THM_JUMP6"), (53, "R_ARM_THM_ALU_PREL_11_0"),
   (54, "R_ARM_THM_PC12"), (55, "R_ARM_ABS32_NOI"), (56, "R_ARM_REL32_NOI"),
   (57, "R_ARM_ALU_PC_G0_NC"), (58, "R_ARM_ALU_PC_G0"), (59, "R_ARM_ALU_PC_G1_NC"),
   (60, "R_ARM_ALU_PC_G1"), (61, "R_ARM_ALU_PC_G2"), (62, "R_ARM_LDR_PC_G1"),
   (63, "R_ARM_LDR_PC_G2"), (64, "R_ARM_LDRS_PC_G0"), (65, "R_ARM_LDRS_PC_G1"),
   (66, "R_ARM_LDRS_PC_G2"), (67, "R_ARM_LDC_PC_G0"), (68, "R_ARM_LDC_PC_G1"),
   (69, "R_ARM_LDC_PC_G2"), (70, "R_ARM_ALU_SB_G0_NC"), (71, "R_ARM_ALU_SB_G0"),
   (72, "R_ARM_ALU_SB_G1_NC"), (73, "R_ARM_ALU_SB_G1"), (74, "R_ARM_ALU_SB_G2"),
   (75, "R_ARM_LDR_SB_G0"), (76, "R_ARM_LDR_SB_G1"), (77, "R_ARM_LDR_SB_G2"),
   (78, "R_ARM_LDRS_SB_G0"), (79, "R_ARM_LDRS_SB_G1"), (80, "R_ARM_LDRS_SB_G2"),
   (81, "R_ARM_LDC_SB_G0"), (82, "R_ARM_LDC_SB_G1"), (83, "R_ARM_LDC_SB_G2"),
   (84, "R_ARM_MOVW_BREL_NC"), (85, "R_ARM_MOVT_BREL"), (86, "R_ARM_MOVW_BREL"),
   (87, "R_ARM_THM_MOVW_BREL_NC"), (88, "R_ARM_THM_MOVT_BREL"), (89, "R_ARM_THM_MOVW_BREL"),
   (90, "R_ARM_TLS_GOTDESC"), (91, "R_ARM_TLS_CALL"), (92, "R_ARM_TLS_DESCSEQ"),
   (93, "R_ARM_THM_TLS_CALL"), (94, "R_ARM_PLT32_ABS"), (95, "R_ARM_GOT_ABS"),
   (96, "R_ARM_GOT_PREL"), (97, "R_ARM_GOT_BREL12"), (98, "R_ARM_GOTOFF12"),
   (99, "R_ARM_GOTRELAX"), (100, "R_ARM_GNU_VTENTRY"), (101, "R_ARM_GNU_VTINHERIT"),
   (102, "R_ARM_THM_JUMP11"), (103, "R_ARM_THM_JUMP8"), (104, "R_ARM_TLS_GD32"),
   (105, "R_ARM_TLS_LDM32"), (106, "R_ARM_TLS_LDO32"), (107, "R_ARM_TLS_IE32"),
   (108, "R_ARM_TLS_LE32"), (109, "R_ARM_TLS_LDO12"), (110, "R_ARM_TLS_LE12"),
   (111, "R_ARM_TLS_IE12GP"), (112, "R_ARM_PRIVATE_0"), (113, "R_ARM_PRIVATE_1"),
   (114, "R_ARM_PRIVATE_2"), (115, "R_ARM_PRIVATE_3"), (116, "R_ARM_PRIVATE_4"),
   (117, "R_ARM_PRIVATE_5"), (118, "R_ARM_PRIVATE_6"), (119, "R_ARM_PRIVATE_7"),
   (120, "R_ARM_PRIVATE_8"), (121, "R_ARM_PRIVATE_9"), (122, "R_ARM_PRIVATE_10"),
   (123, "R_ARM_PRIVATE_11"), (124, "R_ARM_PRIVATE_12"), (125, "R_ARM_PRIVATE_13"),
   (126, "R_ARM_PRIVATE_14"), (127, "R_ARM_PRIVATE_15"), (128, "R_ARM_ME_TOO"),
   (129, "R_ARM_THM_TLS_DESCSEQ16"), (130, "R_ARM_THM_TLS_DESCSEQ32"), (131, "R_ARM_THM_GOT_BREL12"),
   (132, "R_ARM_THM_ALU_ABS_G0_NC"), (133, "R_ARM_THM_ALU_ABS_G1_NC"), (134, "R_ARM_THM_ALU_ABS_G2_NC"),
   (135, "R_ARM_THM_ALU_ABS_G3"), (160, "R_ARM_IRELATIVE"), (249, "R_ARM_RXPC25"),
   (250, "R_ARM_RSBREL32"), (251, "R_ARM_THM_RPC22"), (252, "R_ARM_RREL32"),
   (253, "R_ARM_RABS32"), (254, "R_ARM_RPC24"), (255, "R_ARM_RBASE")]

/-- Go 1.27.0 elf.go:2080 and stringName at 3634–3657. -/
def rARMString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat armNames false

/-- Go 1.27.0 elf.go:2081. Every possible value has a base name. -/
def rARMGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat armNames true

/-- Pinned exact-name suffixes in index order for 0–135, 160, and
249–255. The specification keeps these separate from the lookup table so
a changed spelling must also satisfy the finite kernel comparison. -/
private def armSpecSuffixes : List String :=
  ["NONE", "PC24", "ABS32", "REL32", "PC13", "ABS16", "ABS12", "THM_ABS5", "ABS8", "SBREL32",
   "THM_PC22", "THM_PC8", "AMP_VCALL9", "SWI24", "THM_SWI8", "XPC25", "THM_XPC22", "TLS_DTPMOD32",
   "TLS_DTPOFF32", "TLS_TPOFF32", "COPY", "GLOB_DAT", "JUMP_SLOT", "RELATIVE", "GOTOFF", "GOTPC",
   "GOT32", "PLT32", "CALL", "JUMP24", "THM_JUMP24", "BASE_ABS", "ALU_PCREL_7_0", "ALU_PCREL_15_8",
   "ALU_PCREL_23_15", "LDR_SBREL_11_10_NC", "ALU_SBREL_19_12_NC", "ALU_SBREL_27_20_CK", "TARGET1",
   "SBREL31", "V4BX", "TARGET2", "PREL31", "MOVW_ABS_NC", "MOVT_ABS", "MOVW_PREL_NC", "MOVT_PREL",
   "THM_MOVW_ABS_NC", "THM_MOVT_ABS", "THM_MOVW_PREL_NC", "THM_MOVT_PREL", "THM_JUMP19",
   "THM_JUMP6", "THM_ALU_PREL_11_0", "THM_PC12", "ABS32_NOI", "REL32_NOI", "ALU_PC_G0_NC",
   "ALU_PC_G0", "ALU_PC_G1_NC", "ALU_PC_G1", "ALU_PC_G2", "LDR_PC_G1", "LDR_PC_G2", "LDRS_PC_G0",
   "LDRS_PC_G1", "LDRS_PC_G2", "LDC_PC_G0", "LDC_PC_G1", "LDC_PC_G2", "ALU_SB_G0_NC", "ALU_SB_G0",
   "ALU_SB_G1_NC", "ALU_SB_G1", "ALU_SB_G2", "LDR_SB_G0", "LDR_SB_G1", "LDR_SB_G2", "LDRS_SB_G0",
   "LDRS_SB_G1", "LDRS_SB_G2", "LDC_SB_G0", "LDC_SB_G1", "LDC_SB_G2", "MOVW_BREL_NC", "MOVT_BREL",
   "MOVW_BREL", "THM_MOVW_BREL_NC", "THM_MOVT_BREL", "THM_MOVW_BREL", "TLS_GOTDESC", "TLS_CALL",
   "TLS_DESCSEQ", "THM_TLS_CALL", "PLT32_ABS", "GOT_ABS", "GOT_PREL", "GOT_BREL12", "GOTOFF12",
   "GOTRELAX", "GNU_VTENTRY", "GNU_VTINHERIT", "THM_JUMP11", "THM_JUMP8", "TLS_GD32", "TLS_LDM32",
   "TLS_LDO32", "TLS_IE32", "TLS_LE32", "TLS_LDO12", "TLS_LE12", "TLS_IE12GP", "PRIVATE_0",
   "PRIVATE_1", "PRIVATE_2", "PRIVATE_3", "PRIVATE_4", "PRIVATE_5", "PRIVATE_6", "PRIVATE_7",
   "PRIVATE_8", "PRIVATE_9", "PRIVATE_10", "PRIVATE_11", "PRIVATE_12", "PRIVATE_13", "PRIVATE_14",
   "PRIVATE_15", "ME_TOO", "THM_TLS_DESCSEQ16", "THM_TLS_DESCSEQ32", "THM_GOT_BREL12",
   "THM_ALU_ABS_G0_NC", "THM_ALU_ABS_G1_NC", "THM_ALU_ABS_G2_NC", "THM_ALU_ABS_G3", "IRELATIVE",
   "RXPC25", "RSBREL32", "THM_RPC22", "RREL32", "RABS32", "RPC24", "RBASE"]

private def nameAt (i : Nat) : String :=
  "R_ARM_" ++ armSpecSuffixes[i]?.getD ""

private def armSpec (n : Nat) : String :=
  if n ≥ 256 then "R_ARM_RBASE+" ++ toString (n - 255)
  else if n ≥ 249 then nameAt (n - 112)
  else if n > 160 then "R_ARM_IRELATIVE+" ++ toString (n - 160)
  else if n = 160 then nameAt 136
  else if n ≥ 136 then "R_ARM_THM_ALU_ABS_G3+" ++ toString (n - 135)
  else nameAt n

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem armFormat_low (n : Nat) (h : n < 256) :
    formatEnumName n armNames false = armSpec n := by
  have checked : ((List.range 256).all fun i =>
      formatEnumName i armNames false == armSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem armFormat_high (n : Nat) (h : n ≥ 256) (goSyntax : Bool) :
    formatEnumName n armNames goSyntax =
      (if goSyntax then "elf." else "") ++ armSpec n := by
  have bounded : (armNames.all fun entry => decide (entry.1 < 256)) = true := by decide
  have miss : armNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : armNames.reverse.find? (fun entry => entry.1 < n) = some (255, "R_ARM_RBASE") := by
    change ((255, "R_ARM_RBASE") :: armNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 255 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, armSpec, h, ← String.append_assoc]

theorem rARMString_spec (value : Int) :
    rARMString value = armSpec (value % 4294967296).toNat := by
  unfold rARMString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 256
  · exact armFormat_low n h
  · simpa using armFormat_high n (by omega) false

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem armGoFormat_low (n : Nat) (h : n < 256) :
    formatEnumName n armNames true = "elf." ++ armSpec n := by
  have checked : ((List.range 256).all fun i =>
      formatEnumName i armNames true == "elf." ++ armSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rARMGoString_spec (value : Int) :
    rARMGoString value = "elf." ++ armSpec (value % 4294967296).toNat := by
  unfold rARMGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 256
  · exact armGoFormat_low n h
  · exact armFormat_high n (by omega) true

end GoLean.Debug.ELF
