
namespace GoLean.Hash.Crc64

abbrev Table := Fin 256 → BitVec 64

def iso : BitVec 64 := 0xd800000000000000
def ecma : BitVec 64 := 0xc96c5795d7870f42

private def step (poly crc : BitVec 64) : BitVec 64 :=
  if crc.getLsbD 0 then (crc >>> 1) ^^^ poly else crc >>> 1

private def steps (poly : BitVec 64) : Nat → BitVec 64 → BitVec 64
  | 0, crc => crc
  | n+1, crc => steps poly n (step poly crc)

/-- Go 1.27.0 hash/crc64/crc64.go:58–72. Generate each entry with eight shifts. -/
def makeTable (poly : BitVec 64) : Table :=
  fun i => steps poly 8 ((BitVec.ofNat 8 i.val).zeroExtend 64)

/-- Go 1.27.0 hash/crc64/crc64.go:46–56. Project table contents and whether
the pointer refers to a cached predefined table. -/
def publicMakeTable (poly : BitVec 64) : Table × Bool :=
  if poly == iso then (makeTable iso, true)
  else if poly == ecma then (makeTable ecma, true)
  else (makeTable poly, false)

private theorem steps_xor (poly x y : BitVec 64) (n : Nat) :
    steps poly n (x ^^^ y) = steps poly n x ^^^ steps poly n y := by
  induction n generalizing x y with
  | zero => rfl
  | succ n ih =>
    simp only [steps]
    have linear : step poly (x ^^^ y) = step poly x ^^^ step poly y := by
      have leftComm (a b c : BitVec 64) : a ^^^ (b ^^^ c) = b ^^^ (a ^^^ c) := by
        rw [← BitVec.xor_assoc, BitVec.xor_comm a b, BitVec.xor_assoc]
      cases hx : x.getLsbD 0 <;> cases hy : y.getLsbD 0 <;>
        simp only [step, BitVec.getLsbD_xor, hx, hy] <;>
        simp [
          BitVec.ushiftRight_xor_distrib,
          BitVec.xor_comm, leftComm]
      rw [← BitVec.xor_assoc, BitVec.xor_self]
      simp
    rw [linear, ih]

theorem makeTable_xor (poly : BitVec 64) (a b : BitVec 8) :
    makeTable poly ⟨(a ^^^ b).toNat, (a ^^^ b).isLt⟩ =
      makeTable poly ⟨a.toNat, a.isLt⟩ ^^^ makeTable poly ⟨b.toNat, b.isLt⟩ := by
  simp only [makeTable, BitVec.ofNat_toNat, BitVec.setWidth_eq]
  have extend : (a ^^^ b).zeroExtend 64 = a.zeroExtend 64 ^^^ b.zeroExtend 64 := by
    exact BitVec.setWidth_xor
  rw [extend, steps_xor]

theorem publicMakeTable_contents (poly : BitVec 64) :
    (publicMakeTable poly).1 = makeTable poly := by
  unfold publicMakeTable
  split
  · next h => rw [beq_iff_eq.mp h]
  · split
    · next h => rw [beq_iff_eq.mp h]
    · rfl

theorem publicMakeTable_cache (poly : BitVec 64) :
    (publicMakeTable poly).2 = (poly == iso || poly == ecma) := by
  have distinct : ecma ≠ iso := by decide
  by_cases hIso : poly = iso <;> by_cases hEcma : poly = ecma <;>
    simp [publicMakeTable, hIso, hEcma, distinct]

/-- Reflected polynomial division subtracts the divisor by XOR exactly
when the discarded binary digit is one. -/
private def reflectedRemainder (poly : Nat) : Nat → Nat → Nat
  | 0, value => value
  | rounds + 1, value =>
    reflectedRemainder poly rounds
      (if value % 2 = 1 then (value / 2) ^^^ poly else value / 2)

private theorem steps_remainder (poly : BitVec 64) (rounds : Nat) (value : BitVec 64) :
    (steps poly rounds value).toNat = reflectedRemainder poly.toNat rounds value.toNat := by
  induction rounds generalizing value with
  | zero => rfl
  | succ rounds ih =>
    rw [steps, ih, reflectedRemainder]
    simp [step, BitVec.getLsbD]
    split <;> simp_all [Nat.shiftRight_eq_div_pow]

theorem makeTable_remainder (poly : BitVec 64) (index : Fin 256) :
    (makeTable poly index).toNat = reflectedRemainder poly.toNat 8 index.val := by
  have fits : index.val < 18446744073709551616 := by omega
  simp [makeTable, steps_remainder, BitVec.toNat_setWidth, Nat.mod_eq_of_lt fits]

theorem publicMakeTable_remainder (poly : BitVec 64) (index : Fin 256) :
    ((publicMakeTable poly).1 index).toNat = reflectedRemainder poly.toNat 8 index.val := by
  rw [publicMakeTable_contents, makeTable_remainder]

end GoLean.Hash.Crc64
