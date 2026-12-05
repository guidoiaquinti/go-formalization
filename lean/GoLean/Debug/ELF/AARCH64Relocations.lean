import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- AArch64 relocation names, Go 1.27.0 elf.go:1579–1710. -/
private def aarch64Names : List (Nat × String) :=
  [(0, "R_AARCH64_NONE"), (1, "R_AARCH64_P32_ABS32"),
   (2, "R_AARCH64_P32_ABS16"), (3, "R_AARCH64_P32_PREL32"),
   (4, "R_AARCH64_P32_PREL16"), (5, "R_AARCH64_P32_MOVW_UABS_G0"),
   (6, "R_AARCH64_P32_MOVW_UABS_G0_NC"), (7, "R_AARCH64_P32_MOVW_UABS_G1"),
   (8, "R_AARCH64_P32_MOVW_SABS_G0"), (9, "R_AARCH64_P32_LD_PREL_LO19"),
   (10, "R_AARCH64_P32_ADR_PREL_LO21"), (11, "R_AARCH64_P32_ADR_PREL_PG_HI21"),
   (12, "R_AARCH64_P32_ADD_ABS_LO12_NC"), (13, "R_AARCH64_P32_LDST8_ABS_LO12_NC"),
   (14, "R_AARCH64_P32_LDST16_ABS_LO12_NC"), (15, "R_AARCH64_P32_LDST32_ABS_LO12_NC"),
   (16, "R_AARCH64_P32_LDST64_ABS_LO12_NC"), (17, "R_AARCH64_P32_LDST128_ABS_LO12_NC"),
   (18, "R_AARCH64_P32_TSTBR14"), (19, "R_AARCH64_P32_CONDBR19"),
   (20, "R_AARCH64_P32_JUMP26"), (21, "R_AARCH64_P32_CALL26"),
   (25, "R_AARCH64_P32_GOT_LD_PREL19"), (26, "R_AARCH64_P32_ADR_GOT_PAGE"),
   (27, "R_AARCH64_P32_LD32_GOT_LO12_NC"), (81, "R_AARCH64_P32_TLSGD_ADR_PAGE21"),
   (82, "R_AARCH64_P32_TLSGD_ADD_LO12_NC"), (103, "R_AARCH64_P32_TLSIE_ADR_GOTTPREL_PAGE21"),
   (104, "R_AARCH64_P32_TLSIE_LD32_GOTTPREL_LO12_NC"), (105, "R_AARCH64_P32_TLSIE_LD_GOTTPREL_PREL19"),
   (106, "R_AARCH64_P32_TLSLE_MOVW_TPREL_G1"), (107, "R_AARCH64_P32_TLSLE_MOVW_TPREL_G0"),
   (108, "R_AARCH64_P32_TLSLE_MOVW_TPREL_G0_NC"), (109, "R_AARCH64_P32_TLSLE_ADD_TPREL_HI12"),
   (110, "R_AARCH64_P32_TLSLE_ADD_TPREL_LO12"), (111, "R_AARCH64_P32_TLSLE_ADD_TPREL_LO12_NC"),
   (122, "R_AARCH64_P32_TLSDESC_LD_PREL19"), (123, "R_AARCH64_P32_TLSDESC_ADR_PREL21"),
   (124, "R_AARCH64_P32_TLSDESC_ADR_PAGE21"), (125, "R_AARCH64_P32_TLSDESC_LD32_LO12_NC"),
   (126, "R_AARCH64_P32_TLSDESC_ADD_LO12_NC"), (127, "R_AARCH64_P32_TLSDESC_CALL"),
   (180, "R_AARCH64_P32_COPY"), (181, "R_AARCH64_P32_GLOB_DAT"),
   (182, "R_AARCH64_P32_JUMP_SLOT"), (183, "R_AARCH64_P32_RELATIVE"),
   (184, "R_AARCH64_P32_TLS_DTPMOD"), (185, "R_AARCH64_P32_TLS_DTPREL"),
   (186, "R_AARCH64_P32_TLS_TPREL"), (187, "R_AARCH64_P32_TLSDESC"),
   (188, "R_AARCH64_P32_IRELATIVE"), (256, "R_AARCH64_NULL"),
   (257, "R_AARCH64_ABS64"), (258, "R_AARCH64_ABS32"),
   (259, "R_AARCH64_ABS16"), (260, "R_AARCH64_PREL64"),
   (261, "R_AARCH64_PREL32"), (262, "R_AARCH64_PREL16"),
   (263, "R_AARCH64_MOVW_UABS_G0"), (264, "R_AARCH64_MOVW_UABS_G0_NC"),
   (265, "R_AARCH64_MOVW_UABS_G1"), (266, "R_AARCH64_MOVW_UABS_G1_NC"),
   (267, "R_AARCH64_MOVW_UABS_G2"), (268, "R_AARCH64_MOVW_UABS_G2_NC"),
   (269, "R_AARCH64_MOVW_UABS_G3"), (270, "R_AARCH64_MOVW_SABS_G0"),
   (271, "R_AARCH64_MOVW_SABS_G1"), (272, "R_AARCH64_MOVW_SABS_G2"),
   (273, "R_AARCH64_LD_PREL_LO19"), (274, "R_AARCH64_ADR_PREL_LO21"),
   (275, "R_AARCH64_ADR_PREL_PG_HI21"), (276, "R_AARCH64_ADR_PREL_PG_HI21_NC"),
   (277, "R_AARCH64_ADD_ABS_LO12_NC"), (278, "R_AARCH64_LDST8_ABS_LO12_NC"),
   (279, "R_AARCH64_TSTBR14"), (280, "R_AARCH64_CONDBR19"),
   (282, "R_AARCH64_JUMP26"), (283, "R_AARCH64_CALL26"),
   (284, "R_AARCH64_LDST16_ABS_LO12_NC"), (285, "R_AARCH64_LDST32_ABS_LO12_NC"),
   (286, "R_AARCH64_LDST64_ABS_LO12_NC"), (299, "R_AARCH64_LDST128_ABS_LO12_NC"),
   (309, "R_AARCH64_GOT_LD_PREL19"), (310, "R_AARCH64_LD64_GOTOFF_LO15"),
   (311, "R_AARCH64_ADR_GOT_PAGE"), (312, "R_AARCH64_LD64_GOT_LO12_NC"),
   (313, "R_AARCH64_LD64_GOTPAGE_LO15"), (512, "R_AARCH64_TLSGD_ADR_PREL21"),
   (513, "R_AARCH64_TLSGD_ADR_PAGE21"), (514, "R_AARCH64_TLSGD_ADD_LO12_NC"),
   (515, "R_AARCH64_TLSGD_MOVW_G1"), (516, "R_AARCH64_TLSGD_MOVW_G0_NC"),
   (517, "R_AARCH64_TLSLD_ADR_PREL21"), (518, "R_AARCH64_TLSLD_ADR_PAGE21"),
   (539, "R_AARCH64_TLSIE_MOVW_GOTTPREL_G1"), (540, "R_AARCH64_TLSIE_MOVW_GOTTPREL_G0_NC"),
   (541, "R_AARCH64_TLSIE_ADR_GOTTPREL_PAGE21"), (542, "R_AARCH64_TLSIE_LD64_GOTTPREL_LO12_NC"),
   (543, "R_AARCH64_TLSIE_LD_GOTTPREL_PREL19"), (544, "R_AARCH64_TLSLE_MOVW_TPREL_G2"),
   (545, "R_AARCH64_TLSLE_MOVW_TPREL_G1"), (546, "R_AARCH64_TLSLE_MOVW_TPREL_G1_NC"),
   (547, "R_AARCH64_TLSLE_MOVW_TPREL_G0"), (548, "R_AARCH64_TLSLE_MOVW_TPREL_G0_NC"),
   (549, "R_AARCH64_TLSLE_ADD_TPREL_HI12"), (550, "R_AARCH64_TLSLE_ADD_TPREL_LO12"),
   (551, "R_AARCH64_TLSLE_ADD_TPREL_LO12_NC"), (560, "R_AARCH64_TLSDESC_LD_PREL19"),
   (561, "R_AARCH64_TLSDESC_ADR_PREL21"), (562, "R_AARCH64_TLSDESC_ADR_PAGE21"),
   (563, "R_AARCH64_TLSDESC_LD64_LO12_NC"), (564, "R_AARCH64_TLSDESC_ADD_LO12_NC"),
   (565, "R_AARCH64_TLSDESC_OFF_G1"), (566, "R_AARCH64_TLSDESC_OFF_G0_NC"),
   (567, "R_AARCH64_TLSDESC_LDR"), (568, "R_AARCH64_TLSDESC_ADD"),
   (569, "R_AARCH64_TLSDESC_CALL"), (570, "R_AARCH64_TLSLE_LDST128_TPREL_LO12"),
   (571, "R_AARCH64_TLSLE_LDST128_TPREL_LO12_NC"), (572, "R_AARCH64_TLSLD_LDST128_DTPREL_LO12"),
   (573, "R_AARCH64_TLSLD_LDST128_DTPREL_LO12_NC"), (1024, "R_AARCH64_COPY"),
   (1025, "R_AARCH64_GLOB_DAT"), (1026, "R_AARCH64_JUMP_SLOT"),
   (1027, "R_AARCH64_RELATIVE"), (1028, "R_AARCH64_TLS_DTPMOD64"),
   (1029, "R_AARCH64_TLS_DTPREL64"), (1030, "R_AARCH64_TLS_TPREL64"),
   (1031, "R_AARCH64_TLSDESC"), (1032, "R_AARCH64_IRELATIVE")]

/-- Go 1.27.0 elf.go:1712 and stringName at 3634–3657. -/
def rAARCH64String (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat aarch64Names false

/-- The suffixes of the pinned relocation constants, grouped in descending
    contiguous blocks independently of the lookup table. -/
private def aarch64Blocks : List (Nat × List String) :=
  [(1024, ["COPY", "GLOB_DAT", "JUMP_SLOT", "RELATIVE",
      "TLS_DTPMOD64", "TLS_DTPREL64", "TLS_TPREL64", "TLSDESC",
      "IRELATIVE"]),
   (560, ["TLSDESC_LD_PREL19", "TLSDESC_ADR_PREL21", "TLSDESC_ADR_PAGE21", "TLSDESC_LD64_LO12_NC",
      "TLSDESC_ADD_LO12_NC", "TLSDESC_OFF_G1", "TLSDESC_OFF_G0_NC", "TLSDESC_LDR",
      "TLSDESC_ADD", "TLSDESC_CALL", "TLSLE_LDST128_TPREL_LO12", "TLSLE_LDST128_TPREL_LO12_NC",
      "TLSLD_LDST128_DTPREL_LO12", "TLSLD_LDST128_DTPREL_LO12_NC"]),
   (539, ["TLSIE_MOVW_GOTTPREL_G1", "TLSIE_MOVW_GOTTPREL_G0_NC", "TLSIE_ADR_GOTTPREL_PAGE21", "TLSIE_LD64_GOTTPREL_LO12_NC",
      "TLSIE_LD_GOTTPREL_PREL19", "TLSLE_MOVW_TPREL_G2", "TLSLE_MOVW_TPREL_G1", "TLSLE_MOVW_TPREL_G1_NC",
      "TLSLE_MOVW_TPREL_G0", "TLSLE_MOVW_TPREL_G0_NC", "TLSLE_ADD_TPREL_HI12", "TLSLE_ADD_TPREL_LO12",
      "TLSLE_ADD_TPREL_LO12_NC"]),
   (512, ["TLSGD_ADR_PREL21", "TLSGD_ADR_PAGE21", "TLSGD_ADD_LO12_NC", "TLSGD_MOVW_G1",
      "TLSGD_MOVW_G0_NC", "TLSLD_ADR_PREL21", "TLSLD_ADR_PAGE21"]),
   (309, ["GOT_LD_PREL19", "LD64_GOTOFF_LO15", "ADR_GOT_PAGE", "LD64_GOT_LO12_NC",
      "LD64_GOTPAGE_LO15"]),
   (299, ["LDST128_ABS_LO12_NC"]),
   (282, ["JUMP26", "CALL26", "LDST16_ABS_LO12_NC", "LDST32_ABS_LO12_NC",
      "LDST64_ABS_LO12_NC"]),
   (256, ["NULL", "ABS64", "ABS32", "ABS16",
      "PREL64", "PREL32", "PREL16", "MOVW_UABS_G0",
      "MOVW_UABS_G0_NC", "MOVW_UABS_G1", "MOVW_UABS_G1_NC", "MOVW_UABS_G2",
      "MOVW_UABS_G2_NC", "MOVW_UABS_G3", "MOVW_SABS_G0", "MOVW_SABS_G1",
      "MOVW_SABS_G2", "LD_PREL_LO19", "ADR_PREL_LO21", "ADR_PREL_PG_HI21",
      "ADR_PREL_PG_HI21_NC", "ADD_ABS_LO12_NC", "LDST8_ABS_LO12_NC", "TSTBR14",
      "CONDBR19"]),
   (180, ["P32_COPY", "P32_GLOB_DAT", "P32_JUMP_SLOT", "P32_RELATIVE",
      "P32_TLS_DTPMOD", "P32_TLS_DTPREL", "P32_TLS_TPREL", "P32_TLSDESC",
      "P32_IRELATIVE"]),
   (122, ["P32_TLSDESC_LD_PREL19", "P32_TLSDESC_ADR_PREL21", "P32_TLSDESC_ADR_PAGE21", "P32_TLSDESC_LD32_LO12_NC",
      "P32_TLSDESC_ADD_LO12_NC", "P32_TLSDESC_CALL"]),
   (103, ["P32_TLSIE_ADR_GOTTPREL_PAGE21", "P32_TLSIE_LD32_GOTTPREL_LO12_NC", "P32_TLSIE_LD_GOTTPREL_PREL19", "P32_TLSLE_MOVW_TPREL_G1",
      "P32_TLSLE_MOVW_TPREL_G0", "P32_TLSLE_MOVW_TPREL_G0_NC", "P32_TLSLE_ADD_TPREL_HI12", "P32_TLSLE_ADD_TPREL_LO12",
      "P32_TLSLE_ADD_TPREL_LO12_NC"]),
   (81, ["P32_TLSGD_ADR_PAGE21", "P32_TLSGD_ADD_LO12_NC"]),
   (25, ["P32_GOT_LD_PREL19", "P32_ADR_GOT_PAGE", "P32_LD32_GOT_LO12_NC"]),
   (0, ["NONE", "P32_ABS32", "P32_ABS16", "P32_PREL32",
      "P32_PREL16", "P32_MOVW_UABS_G0", "P32_MOVW_UABS_G0_NC", "P32_MOVW_UABS_G1",
      "P32_MOVW_SABS_G0", "P32_LD_PREL_LO19", "P32_ADR_PREL_LO21", "P32_ADR_PREL_PG_HI21",
      "P32_ADD_ABS_LO12_NC", "P32_LDST8_ABS_LO12_NC", "P32_LDST16_ABS_LO12_NC", "P32_LDST32_ABS_LO12_NC",
      "P32_LDST64_ABS_LO12_NC", "P32_LDST128_ABS_LO12_NC", "P32_TSTBR14", "P32_CONDBR19",
      "P32_JUMP26", "P32_CALL26"])]

private def formatBlock (n : Nat) : List (Nat × List String) → String
  | [] => toString n
  | (base, suffixes) :: tail =>
    if n < base then formatBlock n tail
    else
      match suffixes[n - base]? with
      | some suffix => "R_AARCH64_" ++ suffix
      | none =>
        "R_AARCH64_" ++ suffixes.getLastD "" ++ "+" ++ toString (n - (base + suffixes.length - 1))

private def aarch64Spec (n : Nat) : String := formatBlock n aarch64Blocks

set_option maxRecDepth 8192 in
set_option maxHeartbeats 24000000 in
private theorem aarch64Format_low (n : Nat) (h : n < 1033) :
    formatEnumName n aarch64Names false = aarch64Spec n := by
  have checked : ((List.range 1033).all fun i =>
      formatEnumName i aarch64Names false == aarch64Spec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem aarch64Format_high (n : Nat) (h : n ≥ 1033) :
    formatEnumName n aarch64Names false = aarch64Spec n := by
  have bounded : (aarch64Names.all fun entry => decide (entry.1 < 1033)) = true := by decide
  have miss : aarch64Names.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : aarch64Names.reverse.find? (fun entry => entry.1 < n) = some (1032, "R_AARCH64_IRELATIVE") := by
    change ((1032, "R_AARCH64_IRELATIVE") :: aarch64Names.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 1032 < n := by omega
    simp [lt]
  have top : ¬ n < 1024 := by omega
  have outside : ["COPY", "GLOB_DAT", "JUMP_SLOT", "RELATIVE", "TLS_DTPMOD64",
      "TLS_DTPREL64", "TLS_TPREL64", "TLSDESC", "IRELATIVE"][n - 1024]? = none := by
    apply List.getElem?_eq_none_iff.mpr
    change 9 ≤ n - 1024
    omega
  simp [formatEnumName, miss, hit, aarch64Spec, aarch64Blocks, formatBlock, top, outside]


theorem rAARCH64String_spec (value : Int) :
    rAARCH64String value = aarch64Spec (value % 4294967296).toNat := by
  unfold rAARCH64String
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 1033
  · exact aarch64Format_low n h
  · exact aarch64Format_high n (by omega)

/-- Go 1.27.0 elf.go:1713 passes true to the shared enum formatter. -/
def rAARCH64GoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat aarch64Names true

private theorem aarch64Format_qualified (n : Nat) :
    formatEnumName n aarch64Names true = "elf." ++ formatEnumName n aarch64Names false := by
  cases n with
  | zero => rfl
  | succ n =>
    cases exactName : aarch64Names.find? (fun entry => entry.1 == n.succ) with
    | some entry => simp [formatEnumName, exactName]
    | none =>
      cases lowerName : aarch64Names.reverse.find? (fun entry => entry.1 < n.succ) with
      | some entry => simp [formatEnumName, exactName, lowerName, String.append_assoc]
      | none =>
        have zeroListed : (0, "R_AARCH64_NONE") ∈ aarch64Names.reverse :=
          List.mem_reverse.mpr (by simp [aarch64Names])
        have missing := List.find?_eq_none.mp lowerName _ zeroListed
        simp at missing

theorem rAARCH64GoString_spec (value : Int) :
    rAARCH64GoString value = "elf." ++ aarch64Spec (value % 4294967296).toNat := by
  unfold rAARCH64GoString
  rw [aarch64Format_qualified]
  exact congrArg ("elf." ++ ·) (rAARCH64String_spec value)

end GoLean.Debug.ELF
