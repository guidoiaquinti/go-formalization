import GoLean.Debug.ELF.HeaderEnums

namespace GoLean.Debug.ELF

/-- RISC-V relocation names, Go 1.27.0 elf.go:3107–3162. -/
private def riscvNames : List (Nat × String) :=
  [(0, "R_RISCV_NONE"), (1, "R_RISCV_32"), (2, "R_RISCV_64"),
   (3, "R_RISCV_RELATIVE"), (4, "R_RISCV_COPY"), (5, "R_RISCV_JUMP_SLOT"),
   (6, "R_RISCV_TLS_DTPMOD32"), (7, "R_RISCV_TLS_DTPMOD64"), (8, "R_RISCV_TLS_DTPREL32"),
   (9, "R_RISCV_TLS_DTPREL64"), (10, "R_RISCV_TLS_TPREL32"), (11, "R_RISCV_TLS_TPREL64"),
   (16, "R_RISCV_BRANCH"), (17, "R_RISCV_JAL"), (18, "R_RISCV_CALL"),
   (19, "R_RISCV_CALL_PLT"), (20, "R_RISCV_GOT_HI20"), (21, "R_RISCV_TLS_GOT_HI20"),
   (22, "R_RISCV_TLS_GD_HI20"), (23, "R_RISCV_PCREL_HI20"), (24, "R_RISCV_PCREL_LO12_I"),
   (25, "R_RISCV_PCREL_LO12_S"), (26, "R_RISCV_HI20"), (27, "R_RISCV_LO12_I"),
   (28, "R_RISCV_LO12_S"), (29, "R_RISCV_TPREL_HI20"), (30, "R_RISCV_TPREL_LO12_I"),
   (31, "R_RISCV_TPREL_LO12_S"), (32, "R_RISCV_TPREL_ADD"), (33, "R_RISCV_ADD8"),
   (34, "R_RISCV_ADD16"), (35, "R_RISCV_ADD32"), (36, "R_RISCV_ADD64"),
   (37, "R_RISCV_SUB8"), (38, "R_RISCV_SUB16"), (39, "R_RISCV_SUB32"),
   (40, "R_RISCV_SUB64"), (41, "R_RISCV_GNU_VTINHERIT"), (42, "R_RISCV_GNU_VTENTRY"),
   (43, "R_RISCV_ALIGN"), (44, "R_RISCV_RVC_BRANCH"), (45, "R_RISCV_RVC_JUMP"),
   (46, "R_RISCV_RVC_LUI"), (47, "R_RISCV_GPREL_I"), (48, "R_RISCV_GPREL_S"),
   (49, "R_RISCV_TPREL_I"), (50, "R_RISCV_TPREL_S"), (51, "R_RISCV_RELAX"),
   (52, "R_RISCV_SUB6"), (53, "R_RISCV_SET6"), (54, "R_RISCV_SET8"),
   (55, "R_RISCV_SET16"), (56, "R_RISCV_SET32"), (57, "R_RISCV_32_PCREL")]

/-- Go 1.27.0 elf.go:3164 and stringName at 3634–3657. -/
def rRISCVString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat riscvNames false

private def coreSuffixes : List String :=
  ["NONE", "32", "64", "RELATIVE", "COPY", "JUMP_SLOT", "TLS_DTPMOD32",
   "TLS_DTPMOD64", "TLS_DTPREL32", "TLS_DTPREL64", "TLS_TPREL32", "TLS_TPREL64"]

private def extendedSuffixes : List String :=
  ["BRANCH", "JAL", "CALL", "CALL_PLT", "GOT_HI20", "TLS_GOT_HI20", "TLS_GD_HI20",
   "PCREL_HI20", "PCREL_LO12_I", "PCREL_LO12_S", "HI20", "LO12_I", "LO12_S", "TPREL_HI20",
   "TPREL_LO12_I", "TPREL_LO12_S", "TPREL_ADD", "ADD8", "ADD16", "ADD32", "ADD64",
   "SUB8", "SUB16", "SUB32", "SUB64", "GNU_VTINHERIT", "GNU_VTENTRY", "ALIGN",
   "RVC_BRANCH", "RVC_JUMP", "RVC_LUI", "GPREL_I", "GPREL_S", "TPREL_I", "TPREL_S",
   "RELAX", "SUB6", "SET6", "SET8", "SET16", "SET32", "32_PCREL"]

private def riscvSpec (n : Nat) : String :=
  if n ≥ 58 then "R_RISCV_32_PCREL+" ++ toString (n - 57)
  else if n ≥ 16 then "R_RISCV_" ++ extendedSuffixes[n - 16]?.getD ""
  else if n ≥ 12 then "R_RISCV_TLS_TPREL64+" ++ toString (n - 11)
  else "R_RISCV_" ++ coreSuffixes[n]?.getD ""

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem riscvFormat_low (n : Nat) (h : n < 58) :
    formatEnumName n riscvNames false = riscvSpec n := by
  have checked : ((List.range 58).all fun i =>
      formatEnumName i riscvNames false == riscvSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

private theorem riscvFormat_high (n : Nat) (h : n ≥ 58) (goSyntax : Bool) :
    formatEnumName n riscvNames goSyntax =
      (if goSyntax then "elf." else "") ++ riscvSpec n := by
  have bounded : (riscvNames.all fun entry => decide (entry.1 < 58)) = true := by decide
  have miss : riscvNames.find? (fun entry => entry.1 == n) = none := by
    apply List.find?_eq_none.mpr
    intro entry member
    have low := of_decide_eq_true (List.all_eq_true.mp bounded entry member)
    simp only [beq_iff_eq]
    omega
  have hit : riscvNames.reverse.find? (fun entry => entry.1 < n) = some (57, "R_RISCV_32_PCREL") := by
    change ((57, "R_RISCV_32_PCREL") :: riscvNames.reverse.tail).find?
      (fun entry => entry.1 < n) = _
    have lt : 57 < n := by omega
    simp [lt]
  cases goSyntax <;> simp [formatEnumName, miss, hit, riscvSpec, h, ← String.append_assoc]

theorem rRISCVString_spec (value : Int) :
    rRISCVString value = riscvSpec (value % 4294967296).toNat := by
  unfold rRISCVString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 58
  · exact riscvFormat_low n h
  · simpa using riscvFormat_high n (by omega) false

/-- Go 1.27.0 elf.go:3165 passes true to the shared enum formatter. -/
def rRISCVGoString (value : Int) : String :=
  formatEnumName (value % 4294967296).toNat riscvNames true

set_option maxRecDepth 4096 in
set_option maxHeartbeats 2000000 in
private theorem riscvGoFormat_low (n : Nat) (h : n < 58) :
    formatEnumName n riscvNames true = "elf." ++ riscvSpec n := by
  have checked : ((List.range 58).all fun i =>
      formatEnumName i riscvNames true == "elf." ++ riscvSpec i) = true := by decide
  exact beq_iff_eq.mp (List.all_eq_true.mp checked n (List.mem_range.mpr h))

theorem rRISCVGoString_spec (value : Int) :
    rRISCVGoString value = "elf." ++ riscvSpec (value % 4294967296).toNat := by
  unfold rRISCVGoString
  generalize (value % 4294967296).toNat = n
  by_cases h : n < 58
  · exact riscvGoFormat_low n h
  · exact riscvFormat_high n (by omega) true

end GoLean.Debug.ELF
