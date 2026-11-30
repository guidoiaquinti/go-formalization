import GoLean.Compress.Flate.EncoderCost

namespace GoLean.Compress.Flate

def codegenOrder : List Nat :=
  [16, 17, 18, 0, 8, 7, 9, 6, 10, 5, 11, 4, 12, 3, 13, 2, 14, 1, 15]

private def frequencyAt (frequencies : List (BitVec 16)) (index : Nat) : BitVec 16 :=
  frequencies[index]?.getD 0

private def trimCodegens (frequencies : List (BitVec 16)) : Nat → List Nat → Nat
  | count, [] => count
  | count, symbol :: rest =>
    if count > 4 && frequencyAt frequencies symbol == 0 then
      trimCodegens frequencies (count - 1) rest
    else count

/-- Go 1.27.0 huffman_bit_writer.go:104,147,366–372. -/
def codegens (frequencies : List (BitVec 16)) : Nat :=
  trimCodegens frequencies codegenOrder.length codegenOrder.reverse

/-- Go 1.27.0 huffman_bit_writer.go:375–385. Models initialized writers
with full frequency and code tables using the existing weighted cost model. -/
def headerSize (frequencies : List (BitVec 16)) (codes : List HCode) : CostResult × Nat :=
  let count := codegens frequencies
  let cost := match bitLength 64 (some codes) frequencies with
    | .value weighted =>
      .value (3 + 5 + 5 + 4 + 3 * count + weighted +
        (frequencyAt frequencies 16).toNat * 2 +
        (frequencyAt frequencies 17).toNat * 3 +
        (frequencyAt frequencies 18).toNat * 7)
    | failure => failure
  (cost, count)

private theorem trimCodegens_bounds (frequencies : List (BitVec 16))
    (order : List Nat) (count : Nat) (atLeast : 4 ≤ count) :
    4 ≤ trimCodegens frequencies count order ∧ trimCodegens frequencies count order ≤ count := by
  induction order generalizing count with
  | nil => simp [trimCodegens, atLeast]
  | cons symbol rest ih =>
    simp only [trimCodegens]
    split
    · rename_i trim
      have room : 4 < count := by
        have criteria := Bool.and_eq_true_iff.mp trim
        exact of_decide_eq_true criteria.1
      have bounds := ih (count - 1) (by omega)
      omega
    · exact ⟨atLeast, Nat.le_refl _⟩

theorem codegens_bounds (frequencies : List (BitVec 16)) :
    4 ≤ codegens frequencies ∧ codegens frequencies ≤ 19 :=
  trimCodegens_bounds frequencies codegenOrder.reverse 19 (by decide)

theorem codegens_emptyHistogram : codegens (List.replicate 19 0) = 4 := rfl

theorem headerSize_emptyHistogram (codes : List HCode) :
    headerSize (List.replicate 19 0) codes = (.value 29, 4) := rfl

theorem headerSize_count (frequencies : List (BitVec 16)) (codes : List HCode) :
    (headerSize frequencies codes).2 = codegens frequencies := rfl

end GoLean.Compress.Flate
