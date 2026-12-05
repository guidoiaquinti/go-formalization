import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- PowerPC64 relocation names, Go 1.27.0 elf.go:2880–3042. -/
private def ppc64Names : List (Nat × String) :=
  [(0, "R_PPC64_NONE"), (1, "R_PPC64_ADDR32"),
   (2, "R_PPC64_ADDR24"), (3, "R_PPC64_ADDR16"),
   (4, "R_PPC64_ADDR16_LO"), (5, "R_PPC64_ADDR16_HI"),
   (6, "R_PPC64_ADDR16_HA"), (7, "R_PPC64_ADDR14"),
   (8, "R_PPC64_ADDR14_BRTAKEN"), (9, "R_PPC64_ADDR14_BRNTAKEN"),
   (10, "R_PPC64_REL24"), (11, "R_PPC64_REL14"),
   (12, "R_PPC64_REL14_BRTAKEN"), (13, "R_PPC64_REL14_BRNTAKEN"),
   (14, "R_PPC64_GOT16"), (15, "R_PPC64_GOT16_LO"),
   (16, "R_PPC64_GOT16_HI"), (17, "R_PPC64_GOT16_HA"),
   (19, "R_PPC64_COPY"), (20, "R_PPC64_GLOB_DAT"),
   (21, "R_PPC64_JMP_SLOT"), (22, "R_PPC64_RELATIVE"),
   (24, "R_PPC64_UADDR32"), (25, "R_PPC64_UADDR16"),
   (26, "R_PPC64_REL32"), (27, "R_PPC64_PLT32"),
   (28, "R_PPC64_PLTREL32"), (29, "R_PPC64_PLT16_LO"),
   (30, "R_PPC64_PLT16_HI"), (31, "R_PPC64_PLT16_HA"),
   (33, "R_PPC64_SECTOFF"), (34, "R_PPC64_SECTOFF_LO"),
   (35, "R_PPC64_SECTOFF_HI"), (36, "R_PPC64_SECTOFF_HA"),
   (37, "R_PPC64_REL30"), (38, "R_PPC64_ADDR64"),
   (39, "R_PPC64_ADDR16_HIGHER"), (40, "R_PPC64_ADDR16_HIGHERA"),
   (41, "R_PPC64_ADDR16_HIGHEST"), (42, "R_PPC64_ADDR16_HIGHESTA"),
   (43, "R_PPC64_UADDR64"), (44, "R_PPC64_REL64"),
   (45, "R_PPC64_PLT64"), (46, "R_PPC64_PLTREL64"),
   (47, "R_PPC64_TOC16"), (48, "R_PPC64_TOC16_LO"),
   (49, "R_PPC64_TOC16_HI"), (50, "R_PPC64_TOC16_HA"),
   (51, "R_PPC64_TOC"), (52, "R_PPC64_PLTGOT16"),
   (53, "R_PPC64_PLTGOT16_LO"), (54, "R_PPC64_PLTGOT16_HI"),
   (55, "R_PPC64_PLTGOT16_HA"), (56, "R_PPC64_ADDR16_DS"),
   (57, "R_PPC64_ADDR16_LO_DS"), (58, "R_PPC64_GOT16_DS"),
   (59, "R_PPC64_GOT16_LO_DS"), (60, "R_PPC64_PLT16_LO_DS"),
   (61, "R_PPC64_SECTOFF_DS"), (62, "R_PPC64_SECTOFF_LO_DS"),
   (63, "R_PPC64_TOC16_DS"), (64, "R_PPC64_TOC16_LO_DS"),
   (65, "R_PPC64_PLTGOT16_DS"), (66, "R_PPC64_PLTGOT_LO_DS"),
   (67, "R_PPC64_TLS"), (68, "R_PPC64_DTPMOD64"),
   (69, "R_PPC64_TPREL16"), (70, "R_PPC64_TPREL16_LO"),
   (71, "R_PPC64_TPREL16_HI"), (72, "R_PPC64_TPREL16_HA"),
   (73, "R_PPC64_TPREL64"), (74, "R_PPC64_DTPREL16"),
   (75, "R_PPC64_DTPREL16_LO"), (76, "R_PPC64_DTPREL16_HI"),
   (77, "R_PPC64_DTPREL16_HA"), (78, "R_PPC64_DTPREL64"),
   (79, "R_PPC64_GOT_TLSGD16"), (80, "R_PPC64_GOT_TLSGD16_LO"),
   (81, "R_PPC64_GOT_TLSGD16_HI"), (82, "R_PPC64_GOT_TLSGD16_HA"),
   (83, "R_PPC64_GOT_TLSLD16"), (84, "R_PPC64_GOT_TLSLD16_LO"),
   (85, "R_PPC64_GOT_TLSLD16_HI"), (86, "R_PPC64_GOT_TLSLD16_HA"),
   (87, "R_PPC64_GOT_TPREL16_DS"), (88, "R_PPC64_GOT_TPREL16_LO_DS"),
   (89, "R_PPC64_GOT_TPREL16_HI"), (90, "R_PPC64_GOT_TPREL16_HA"),
   (91, "R_PPC64_GOT_DTPREL16_DS"), (92, "R_PPC64_GOT_DTPREL16_LO_DS"),
   (93, "R_PPC64_GOT_DTPREL16_HI"), (94, "R_PPC64_GOT_DTPREL16_HA"),
   (95, "R_PPC64_TPREL16_DS"), (96, "R_PPC64_TPREL16_LO_DS"),
   (97, "R_PPC64_TPREL16_HIGHER"), (98, "R_PPC64_TPREL16_HIGHERA"),
   (99, "R_PPC64_TPREL16_HIGHEST"), (100, "R_PPC64_TPREL16_HIGHESTA"),
   (101, "R_PPC64_DTPREL16_DS"), (102, "R_PPC64_DTPREL16_LO_DS"),
   (103, "R_PPC64_DTPREL16_HIGHER"), (104, "R_PPC64_DTPREL16_HIGHERA"),
   (105, "R_PPC64_DTPREL16_HIGHEST"), (106, "R_PPC64_DTPREL16_HIGHESTA"),
   (107, "R_PPC64_TLSGD"), (108, "R_PPC64_TLSLD"),
   (109, "R_PPC64_TOCSAVE"), (110, "R_PPC64_ADDR16_HIGH"),
   (111, "R_PPC64_ADDR16_HIGHA"), (112, "R_PPC64_TPREL16_HIGH"),
   (113, "R_PPC64_TPREL16_HIGHA"), (114, "R_PPC64_DTPREL16_HIGH"),
   (115, "R_PPC64_DTPREL16_HIGHA"), (116, "R_PPC64_REL24_NOTOC"),
   (117, "R_PPC64_ADDR64_LOCAL"), (118, "R_PPC64_ENTRY"),
   (119, "R_PPC64_PLTSEQ"), (120, "R_PPC64_PLTCALL"),
   (121, "R_PPC64_PLTSEQ_NOTOC"), (122, "R_PPC64_PLTCALL_NOTOC"),
   (123, "R_PPC64_PCREL_OPT"), (124, "R_PPC64_REL24_P9NOTOC"),
   (128, "R_PPC64_D34"), (129, "R_PPC64_D34_LO"),
   (130, "R_PPC64_D34_HI30"), (131, "R_PPC64_D34_HA30"),
   (132, "R_PPC64_PCREL34"), (133, "R_PPC64_GOT_PCREL34"),
   (134, "R_PPC64_PLT_PCREL34"), (135, "R_PPC64_PLT_PCREL34_NOTOC"),
   (136, "R_PPC64_ADDR16_HIGHER34"), (137, "R_PPC64_ADDR16_HIGHERA34"),
   (138, "R_PPC64_ADDR16_HIGHEST34"), (139, "R_PPC64_ADDR16_HIGHESTA34"),
   (140, "R_PPC64_REL16_HIGHER34"), (141, "R_PPC64_REL16_HIGHERA34"),
   (142, "R_PPC64_REL16_HIGHEST34"), (143, "R_PPC64_REL16_HIGHESTA34"),
   (144, "R_PPC64_D28"), (145, "R_PPC64_PCREL28"),
   (146, "R_PPC64_TPREL34"), (147, "R_PPC64_DTPREL34"),
   (148, "R_PPC64_GOT_TLSGD_PCREL34"), (149, "R_PPC64_GOT_TLSLD_PCREL34"),
   (150, "R_PPC64_GOT_TPREL_PCREL34"), (151, "R_PPC64_GOT_DTPREL_PCREL34"),
   (240, "R_PPC64_REL16_HIGH"), (241, "R_PPC64_REL16_HIGHA"),
   (242, "R_PPC64_REL16_HIGHER"), (243, "R_PPC64_REL16_HIGHERA"),
   (244, "R_PPC64_REL16_HIGHEST"), (245, "R_PPC64_REL16_HIGHESTA"),
   (246, "R_PPC64_REL16DX_HA"), (247, "R_PPC64_JMP_IREL"),
   (248, "R_PPC64_IRELATIVE"), (249, "R_PPC64_REL16"),
   (250, "R_PPC64_REL16_LO"), (251, "R_PPC64_REL16_HI"),
   (252, "R_PPC64_REL16_HA"), (253, "R_PPC64_GNU_VTINHERIT"),
   (254, "R_PPC64_GNU_VTENTRY")]

/-- Go 1.27.0 elf.go:3044 and stringName at 3634–3657. -/
def rPPC64String (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat ppc64Names false

private def lastSuffixes : List String :=
  ["REL16_HIGH", "REL16_HIGHA", "REL16_HIGHER", "REL16_HIGHERA",
      "REL16_HIGHEST", "REL16_HIGHESTA", "REL16DX_HA", "JMP_IREL",
      "IRELATIVE", "REL16", "REL16_LO", "REL16_HI",
      "REL16_HA", "GNU_VTINHERIT", "GNU_VTENTRY"]

/-- The suffixes of the pinned relocation constants, grouped in descending
    contiguous blocks independently of the lookup table. -/
private def ppc64Blocks : List (Nat × List String) :=
  [(240, lastSuffixes),
   (128, ["D34", "D34_LO", "D34_HI30", "D34_HA30",
      "PCREL34", "GOT_PCREL34", "PLT_PCREL34", "PLT_PCREL34_NOTOC",
      "ADDR16_HIGHER34", "ADDR16_HIGHERA34", "ADDR16_HIGHEST34", "ADDR16_HIGHESTA34",
      "REL16_HIGHER34", "REL16_HIGHERA34", "REL16_HIGHEST34", "REL16_HIGHESTA34",
      "D28", "PCREL28", "TPREL34", "DTPREL34",
      "GOT_TLSGD_PCREL34", "GOT_TLSLD_PCREL34", "GOT_TPREL_PCREL34", "GOT_DTPREL_PCREL34"]),
   (33, ["SECTOFF", "SECTOFF_LO", "SECTOFF_HI", "SECTOFF_HA",
      "REL30", "ADDR64", "ADDR16_HIGHER", "ADDR16_HIGHERA",
      "ADDR16_HIGHEST", "ADDR16_HIGHESTA", "UADDR64", "REL64",
      "PLT64", "PLTREL64", "TOC16", "TOC16_LO",
      "TOC16_HI", "TOC16_HA", "TOC", "PLTGOT16",
      "PLTGOT16_LO", "PLTGOT16_HI", "PLTGOT16_HA", "ADDR16_DS",
      "ADDR16_LO_DS", "GOT16_DS", "GOT16_LO_DS", "PLT16_LO_DS",
      "SECTOFF_DS", "SECTOFF_LO_DS", "TOC16_DS", "TOC16_LO_DS",
      "PLTGOT16_DS", "PLTGOT_LO_DS", "TLS", "DTPMOD64",
      "TPREL16", "TPREL16_LO", "TPREL16_HI", "TPREL16_HA",
      "TPREL64", "DTPREL16", "DTPREL16_LO", "DTPREL16_HI",
      "DTPREL16_HA", "DTPREL64", "GOT_TLSGD16", "GOT_TLSGD16_LO",
      "GOT_TLSGD16_HI", "GOT_TLSGD16_HA", "GOT_TLSLD16", "GOT_TLSLD16_LO",
      "GOT_TLSLD16_HI", "GOT_TLSLD16_HA", "GOT_TPREL16_DS", "GOT_TPREL16_LO_DS",
      "GOT_TPREL16_HI", "GOT_TPREL16_HA", "GOT_DTPREL16_DS", "GOT_DTPREL16_LO_DS",
      "GOT_DTPREL16_HI", "GOT_DTPREL16_HA", "TPREL16_DS", "TPREL16_LO_DS",
      "TPREL16_HIGHER", "TPREL16_HIGHERA", "TPREL16_HIGHEST", "TPREL16_HIGHESTA",
      "DTPREL16_DS", "DTPREL16_LO_DS", "DTPREL16_HIGHER", "DTPREL16_HIGHERA",
      "DTPREL16_HIGHEST", "DTPREL16_HIGHESTA", "TLSGD", "TLSLD",
      "TOCSAVE", "ADDR16_HIGH", "ADDR16_HIGHA", "TPREL16_HIGH",
      "TPREL16_HIGHA", "DTPREL16_HIGH", "DTPREL16_HIGHA", "REL24_NOTOC",
      "ADDR64_LOCAL", "ENTRY", "PLTSEQ", "PLTCALL",
      "PLTSEQ_NOTOC", "PLTCALL_NOTOC", "PCREL_OPT", "REL24_P9NOTOC"]),
   (24, ["UADDR32", "UADDR16", "REL32", "PLT32",
      "PLTREL32", "PLT16_LO", "PLT16_HI", "PLT16_HA"]),
   (19, ["COPY", "GLOB_DAT", "JMP_SLOT", "RELATIVE"]),
   (0, ["NONE", "ADDR32", "ADDR24", "ADDR16",
      "ADDR16_LO", "ADDR16_HI", "ADDR16_HA", "ADDR14",
      "ADDR14_BRTAKEN", "ADDR14_BRNTAKEN", "REL24", "REL14",
      "REL14_BRTAKEN", "REL14_BRNTAKEN", "GOT16", "GOT16_LO",
      "GOT16_HI", "GOT16_HA"])]

private def formatBlock (n : Nat) : List (Nat × List String) → String
  | [] => toString n
  | (base, suffixes) :: tail =>
    if n < base then formatBlock n tail
    else
      match suffixes[n - base]? with
      | some suffix => "R_PPC64_" ++ suffix
      | none =>
        "R_PPC64_" ++ suffixes.getLastD "" ++ "+" ++ toString (n - (base + suffixes.length - 1))

private def ppc64Spec (n : Nat) : String := formatBlock n ppc64Blocks

set_option maxRecDepth 8192 in
set_option maxHeartbeats 6000000 in
private theorem ppc64Format_low (n : Nat) (h : n < 255) :
    formatEnumName n ppc64Names false = ppc64Spec n := by
  have checked : ((List.range 255).all fun i =>
      formatEnumName i ppc64Names false == ppc64Spec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem ppc64Format_high (n : Nat) (h : n ≥ 255) :
    formatEnumName n ppc64Names false = ppc64Spec n := by
  have bounded : (ppc64Names.all fun entry => decide (entry.1 < 255)) = true := by decide
  have miss : ppc64Names.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : ppc64Names.reverse.find? (fun entry => entry.1 < n) = some (254, "R_PPC64_GNU_VTENTRY") := by
    change ((254, "R_PPC64_GNU_VTENTRY") :: ppc64Names.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 254 < n := by omega
    simp [lt]
  have top : ¬ n < 240 := by omega
  have outside : lastSuffixes[n - 240]? = none := by
    apply List.getElem?_eq_none_iff.mpr
    change 15 ≤ n - 240
    omega
  simp [formatEnumName, miss, hit, ppc64Spec, ppc64Blocks, formatBlock, top, outside] <;> simp [lastSuffixes]



theorem rPPC64String_spec (value : Int) :
    rPPC64String value = ppc64Spec (value % 4294967296).toNat := by
  unfold rPPC64String
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 255
  · exact ppc64Format_low n h
  · exact ppc64Format_high n (by omega)

/-- Go 1.27.0 elf.go:3045 passes true to the shared enum formatter. -/
def rPPC64GoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat ppc64Names true

private theorem ppc64Format_qualified (n : Nat) :
    formatEnumName n ppc64Names true = "elf." ++ formatEnumName n ppc64Names false := by
  cases n with
  | zero => rfl
  | succ n =>
    cases exactName : ppc64Names.find? (fun entry => entry.1 == n.succ) with
    | some entry => simp [formatEnumName, exactName]
    | none =>
      cases lowerName : ppc64Names.reverse.find? (fun entry => entry.1 < n.succ) with
      | some entry => simp [formatEnumName, exactName, lowerName, String.append_assoc]
      | none =>
        have zeroListed : (0, "R_PPC64_NONE") ∈ ppc64Names.reverse :=
          List.mem_reverse.mpr List.mem_cons_self
        have missing := List.find?_eq_none.mp lowerName _ zeroListed
        simp at missing

theorem rPPC64GoString_spec (value : Int) :
    rPPC64GoString value = "elf." ++ ppc64Spec (value % 4294967296).toNat := by
  unfold rPPC64GoString
  rw [ppc64Format_qualified]
  exact congrArg ("elf." ++ ·) (rPPC64String_spec value)

end GoLean.Debug.ELF
