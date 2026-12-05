import Init.Data.BitVec.Lemmas
import Init.Data.Int.DivMod

namespace GoLean.Strconv

private def digit (n : Nat) : Nat := if n < 10 then 48 + n else 87 + n

private def reverseDigits (base : Nat) : Nat → Nat → List Nat
  | 0, _ => []
  | fuel + 1, word =>
    if word < base then [digit word]
    else digit (word % base) :: reverseDigits base fuel (word / base)

private def radixDigits (base : Int) (word : Nat) : Option (List Nat) :=
  if base < 2 || base > 36 then none
  else some ((reverseDigits base.toNat 64 word).reverse)

/-- Go 1.27.0 internal/strconv/itoa.go formats the unsigned value in
lowercase, with decimal specialized and other bases delegated to formatBits. -/
def integerFormatUint (word : BitVec 64) (base : Int) : Option (List Nat) :=
  radixDigits base word.toNat

def integerFormatInt (word : BitVec 64) (base : Int) : Option (List Nat) :=
  (radixDigits base word.toInt.natAbs).map
    (fun digits => if word.toInt < 0 then 45 :: digits else digits)

def integerItoa (width : Nat) (word : Int) : Option (List Nat) :=
  integerFormatInt (BitVec.ofInt 64 (BitVec.ofInt width word).toInt) 10

structure FormatBuffer where
  cells : Option (List Nat)
  length : Nat

structure FormatAppend where
  output : Option (List Nat)
  original : Option (List Nat)
  reused : Bool
  panicked : Bool
  deriving DecidableEq

private def emit (buf : FormatBuffer) (neg : Bool) (digits : Option (List Nat)) : FormatAppend :=
  let old := buf.cells.getD []
  let staged := if neg then [45] else []
  let body := digits.getD []
  let out := old.take buf.length ++ staged ++ body
  let keepSign := buf.length + staged.length ≤ old.length
  let reused := keepSign && out.length ≤ old.length
  let kept := if reused then staged ++ body else if keepSign then staged else []
  let original := buf.cells.map (fun _ => old.take buf.length ++ kept ++ old.drop (buf.length + kept.length))
  match digits with
  | none => ⟨none, original, false, true⟩
  | some _ => ⟨some out, original, reused, false⟩

/-- AppendUint appends the complete digit sequence in a single operation. -/
def integerAppendUint (buf : FormatBuffer) (word : BitVec 64) (base : Int) : FormatAppend :=
  emit buf false (integerFormatUint word base)

/-- AppendInt writes a negative sign before delegating, even when radix validation fails. -/
def integerAppendInt (buf : FormatBuffer) (word : BitVec 64) (base : Int) : FormatAppend :=
  emit buf (word.toInt < 0) (radixDigits base word.toInt.natAbs)

def publicFormatUint := integerFormatUint
def publicFormatInt := integerFormatInt
def publicItoa := integerItoa
def publicAppendUint := integerAppendUint
def publicAppendInt := integerAppendInt

theorem integerFormatUint_zero : integerFormatUint 0 10 = some [48] := rfl
theorem integerFormatInt_minimum :
    integerFormatInt 0x8000000000000000 16 =
      some [45,56,48,48,48,48,48,48,48,48,48,48,48,48,48,48,48] := rfl
theorem integerItoa_negative : integerItoa 64 (-3) = some [45,51] := rfl
theorem integerAppendUint_badBase :
    integerAppendUint ⟨some [7,8], 1⟩ 3 1 = ⟨none, some [7,8], false, true⟩ := rfl
theorem integerAppendInt_badBase :
    integerAppendInt ⟨some [7,8], 1⟩ 0xffffffffffffffff 1 =
      ⟨none, some [7,45], false, true⟩ := rfl
/-- Inspect digits as ASCII bytes, independent of the digit producer. -/
def asciiDigitValue (byte : Nat) : Nat :=
  if byte < 97 then byte - 48 else byte - 87

def positionalValue (base : Nat) (bytes : List Nat) : Nat :=
  bytes.foldl (fun value byte => base * value + asciiDigitValue byte) 0

/-- A canonical unsigned numeral is nonempty, represents the requested
magnitude in most-significant-first order, and has no leading zero except
for the single zero digit. Every byte must be a lowercase radix digit. -/
def CanonicalDigits (base magnitude : Nat) (bytes : List Nat) : Prop :=
  bytes ≠ [] ∧ positionalValue base bytes = magnitude ∧
  (∀ byte ∈ bytes, (48 ≤ byte ∧ byte ≤ 57 ∨ 97 ≤ byte ∧ byte ≤ 122) ∧
    asciiDigitValue byte < base) ∧
  (if magnitude = 0 then bytes = [48] else bytes.head? ≠ some 48)

private theorem asciiDigitValue_digit (n : Nat) : asciiDigitValue (digit n) = n := by
  by_cases small : n < 10
  · simp [digit, small, asciiDigitValue, show 48 + n < 97 by omega]
  · simp [digit, small, asciiDigitValue, show ¬ 87 + n < 97 by omega]

private theorem asciiRange_digit (n : Nat) (bound : n < 36) :
    48 ≤ digit n ∧ digit n ≤ 57 ∨ 97 ≤ digit n ∧ digit n ≤ 122 := by
  unfold digit
  split <;> omega

private theorem reverseDigits_value (base fuel word : Nat)
    (baseMin : 2 ≤ base) (baseMax : base ≤ 36) (fits : word < base ^ fuel) (enough : 0 < fuel) :
    CanonicalDigits base word (reverseDigits base fuel word).reverse := by
  induction fuel generalizing word with
  | zero => omega
  | succ fuel ih =>
    by_cases small : word < base
    · have bounded : word < 36 := by omega
      simp only [reverseDigits, small, ite_true, List.reverse_cons, List.reverse_nil,
        List.nil_append, CanonicalDigits, positionalValue, List.foldl_cons,
        Nat.mul_zero, Nat.zero_add, List.foldl_nil, asciiDigitValue_digit, List.mem_singleton,
        forall_eq, asciiRange_digit word bounded, true_and]
      by_cases zero : word = 0
      · simp [zero, digit]
      · simp [zero, digit]
        split <;> omega
    · have quotientFits : word / base < base ^ fuel := by
        apply Nat.div_lt_of_lt_mul
        simpa [Nat.pow_succ, Nat.mul_comm] using fits
      have quotientPositive : 0 < word / base := Nat.div_pos (by omega) (by omega)
      have fuelPositive : 0 < fuel := by
        cases fuel with
        | zero => simp at quotientFits; omega
        | succ => omega
      have reduced := ih (word / base) quotientFits fuelPositive
      have remainder : word % base < base := Nat.mod_lt _ (by omega)
      have bounded : word % base < 36 := by omega
      simp only [reverseDigits, small, ite_false, List.reverse_cons, CanonicalDigits] at *
      obtain ⟨nonempty, value, range, leading⟩ := reduced
      refine ⟨by simp, ?_, ?_, ?_⟩
      · simp only [positionalValue, List.foldl_append, List.foldl_cons, List.foldl_nil,
          asciiDigitValue_digit] at value ⊢
        rw [value]
        exact Nat.div_add_mod _ _
      · intro byte member
        rcases List.mem_append.mp member with left | right
        · exact range byte left
        · simp only [List.mem_singleton] at right
          subst byte
          exact ⟨asciiRange_digit _ bounded, by simpa [asciiDigitValue_digit] using remainder⟩
      · have nonzero : word ≠ 0 := by
          intro zero
          rw [zero, Nat.zero_div] at quotientPositive
          exact Nat.lt_irrefl _ quotientPositive
        rw [ite_eq_right nonzero]
        rw [ite_eq_right (Nat.ne_of_gt quotientPositive)] at leading
        generalize h : (reverseDigits base fuel (word / base)).reverse = digits at leading nonempty ⊢
        cases digits with
        | nil => contradiction
        | cons => exact leading

private theorem signedMagnitudeFits (word : BitVec 64) : word.toInt.natAbs < 2 ^ 64 := by
  have lower := BitVec.le_toInt word
  have upper := BitVec.toInt_lt (x := word)
  simp at lower upper ⊢
  omega

private theorem radixDigits_valid (base : Int) (word : Nat) (fits : word < 2 ^ 64)
    (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, radixDigits base word = some bytes ∧ CanonicalDigits base.toNat word bytes := by
  have min : 2 ≤ base.toNat := by omega
  have max : base.toNat ≤ 36 := by omega
  have enough := Nat.pow_le_pow_left min 64
  refine ⟨_, ?_, reverseDigits_value _ _ _ min max (Nat.lt_of_lt_of_le fits enough) (by decide)⟩
  simp [radixDigits, Int.not_lt.mpr lo, Int.not_lt.mpr hi]

private theorem radixDigits_invalid (base : Int) (word : Nat)
    (invalid : base < 2 ∨ 36 < base) : radixDigits base word = none := by
  simp [radixDigits, invalid]

theorem publicFormatUint_valid (word : BitVec 64) (base : Int) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, publicFormatUint word base = some bytes ∧ CanonicalDigits base.toNat word.toNat bytes :=
  radixDigits_valid base word.toNat word.isLt lo hi

theorem publicFormatUint_invalid (word : BitVec 64) (base : Int) (invalid : base < 2 ∨ 36 < base) :
    publicFormatUint word base = none :=
  radixDigits_invalid base word.toNat invalid

theorem publicFormatInt_valid (word : BitVec 64) (base : Int) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, CanonicalDigits base.toNat word.toInt.natAbs bytes ∧
      publicFormatInt word base = some (if word.toInt < 0 then 45 :: bytes else bytes) := by
  obtain ⟨bytes, digits, canonical⟩ := radixDigits_valid base _ (signedMagnitudeFits word) lo hi
  exact ⟨bytes, canonical, by simp [publicFormatInt, integerFormatInt, digits]⟩

theorem publicFormatInt_invalid (word : BitVec 64) (base : Int) (invalid : base < 2 ∨ 36 < base) :
    publicFormatInt word base = none := by
  simp [publicFormatInt, integerFormatInt, radixDigits_invalid base _ invalid]

theorem publicItoa_decimal (width : Nat) (word : Int) (native : width = 32 ∨ width = 64) :
    let signed := (BitVec.ofInt width word).toInt
    ∃ bytes, CanonicalDigits 10 signed.natAbs bytes ∧
      publicItoa width word = some (if signed < 0 then 45 :: bytes else bytes) := by
  dsimp only
  let signed := (BitVec.ofInt width word).toInt
  have extend : (BitVec.ofInt 64 signed).toInt = signed := by
    have lower := BitVec.le_toInt (BitVec.ofInt width word)
    have upper := BitVec.toInt_lt (x := BitVec.ofInt width word)
    apply BitVec.toInt_ofInt_eq_self (by decide)
    · change -2 ^ (width - 1) ≤ signed at lower
      rcases native with h | h <;> rw [h] at lower
      · exact Int.le_trans (by decide) lower
      · exact lower
    · change signed < 2 ^ (width - 1) at upper
      rcases native with h | h <;> rw [h] at upper
      · exact Int.lt_of_lt_of_le upper (by decide)
      · exact upper
  obtain ⟨bytes, canonical, result⟩ :=
    publicFormatInt_valid (BitVec.ofInt 64 signed) 10 (by decide) (by decide)
  rw [extend] at canonical result
  exact ⟨bytes, canonical, result⟩

/-- Bytes visible through the original allocation after a write of exactly
these suffix bytes starting at the destination length. -/
def backingAfterWrite (buf : FormatBuffer) (suffix : List Nat) : Option (List Nat) :=
  buf.cells.map fun old => old.take buf.length ++ suffix ++ old.drop (buf.length + suffix.length)

private theorem backingAfterWrite_getD (buf : FormatBuffer) (bytes : List Nat) :
    backingAfterWrite buf bytes = buf.cells.map (fun _ =>
      (buf.cells.getD []).take buf.length ++ bytes ++
        (buf.cells.getD []).drop (buf.length + bytes.length)) := by
  cases buf
  rename_i cells length
  cases cells <;> rfl

private theorem backingAfterWrite_empty (buf : FormatBuffer) :
    backingAfterWrite buf [] = buf.cells := by
  cases buf
  rename_i cells length
  cases cells <;> simp [backingAfterWrite, List.take_append_drop]

private theorem mapBackingIdentity (buf : FormatBuffer) :
    buf.cells.map (fun _ => buf.cells.getD []) = buf.cells := by
  cases buf
  rename_i cells length
  cases cells <;> rfl

private theorem emit_valid (buf : FormatBuffer) (negative : Bool) (bytes : List Nat)
    (geometry : buf.length ≤ (buf.cells.getD []).length) :
    let sign := if negative then [45] else []
    let old := buf.cells.getD []
    let fits := buf.length + (sign ++ bytes).length ≤ old.length
    emit buf negative (some bytes) =
      ⟨some (old.take buf.length ++ sign ++ bytes),
       if fits then backingAfterWrite buf (sign ++ bytes)
       else if buf.length + sign.length ≤ old.length then backingAfterWrite buf sign
       else buf.cells, decide fits, false⟩ := by
  dsimp only
  unfold emit
  generalize hs : (if negative = true then [45] else []) = sign
  dsimp only
  by_cases signFits : buf.length + sign.length ≤ (buf.cells.getD []).length
  · by_cases fits : buf.length + (sign.length + bytes.length) ≤ (buf.cells.getD []).length
    · simp [Nat.min_eq_left geometry, signFits, fits, backingAfterWrite_getD]
    · simp [Nat.min_eq_left geometry, signFits, fits, backingAfterWrite_getD]
  · have fits : ¬buf.length + (sign.length + bytes.length) ≤ (buf.cells.getD []).length := by omega
    simp [signFits, fits, mapBackingIdentity]

theorem publicAppendUint_valid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (geometry : buf.length ≤ (buf.cells.getD []).length) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, CanonicalDigits base.toNat word.toNat bytes ∧
      let old := buf.cells.getD []
      let fits := buf.length + bytes.length ≤ old.length
      publicAppendUint buf word base =
        ⟨some (old.take buf.length ++ bytes),
         if fits then backingAfterWrite buf bytes else buf.cells, decide fits, false⟩ := by
  obtain ⟨bytes, digits, canonical⟩ := radixDigits_valid base word.toNat word.isLt lo hi
  refine ⟨bytes, canonical, ?_⟩
  unfold publicAppendUint integerAppendUint integerFormatUint
  rw [digits]
  simpa [geometry, backingAfterWrite_empty] using emit_valid buf false bytes geometry

theorem publicAppendUint_invalid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (invalid : base < 2 ∨ 36 < base) :
    publicAppendUint buf word base = ⟨none, buf.cells, false, true⟩ := by
  unfold publicAppendUint integerAppendUint integerFormatUint
  rw [radixDigits_invalid base _ invalid]
  cases buf
  rename_i cells length
  cases cells <;> simp [emit, List.take_append_drop]

theorem publicAppendInt_valid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (geometry : buf.length ≤ (buf.cells.getD []).length) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, CanonicalDigits base.toNat word.toInt.natAbs bytes ∧
      let sign := if word.toInt < 0 then [45] else []
      let old := buf.cells.getD []
      let fits := buf.length + (sign ++ bytes).length ≤ old.length
      publicAppendInt buf word base =
        ⟨some (old.take buf.length ++ sign ++ bytes),
         if fits then backingAfterWrite buf (sign ++ bytes)
         else if buf.length + sign.length ≤ old.length then backingAfterWrite buf sign
         else buf.cells, decide fits, false⟩ := by
  obtain ⟨bytes, digits, canonical⟩ := radixDigits_valid base _ (signedMagnitudeFits word) lo hi
  refine ⟨bytes, canonical, ?_⟩
  unfold publicAppendInt integerAppendInt
  rw [digits]
  simpa using emit_valid buf (decide (word.toInt < 0)) bytes geometry

theorem publicAppendInt_invalid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (invalid : base < 2 ∨ 36 < base) :
    let old := buf.cells.getD []
    publicAppendInt buf word base =
      ⟨none, if word.toInt < 0 ∧ buf.length < old.length
             then backingAfterWrite buf [45] else buf.cells, false, true⟩ := by
  dsimp only
  unfold publicAppendInt integerAppendInt
  rw [radixDigits_invalid base _ invalid]
  by_cases negative : word.toInt < 0
  · by_cases spare : buf.length < (buf.cells.getD []).length
    · have fits : buf.length + 1 ≤ (buf.cells.getD []).length := by omega
      simp [emit, negative, spare, fits, backingAfterWrite_getD]
    · have full : ¬ buf.length + 1 ≤ (buf.cells.getD []).length := by omega
      simp [emit, negative, spare, full, mapBackingIdentity]
  · simp [emit, negative, mapBackingIdentity]

/- Internal entries share the public wrappers' canonical digit and append proofs. -/
theorem integerFormatUint_valid (word : BitVec 64) (base : Int) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, integerFormatUint word base = some bytes ∧ CanonicalDigits base.toNat word.toNat bytes :=
  publicFormatUint_valid word base lo hi

theorem integerFormatUint_invalid (word : BitVec 64) (base : Int) (invalid : base < 2 ∨ 36 < base) :
    integerFormatUint word base = none :=
  publicFormatUint_invalid word base invalid

theorem integerFormatInt_valid (word : BitVec 64) (base : Int) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, CanonicalDigits base.toNat word.toInt.natAbs bytes ∧
      integerFormatInt word base = some (if word.toInt < 0 then 45 :: bytes else bytes) :=
  publicFormatInt_valid word base lo hi

theorem integerFormatInt_invalid (word : BitVec 64) (base : Int) (invalid : base < 2 ∨ 36 < base) :
    integerFormatInt word base = none :=
  publicFormatInt_invalid word base invalid

theorem integerItoa_decimal (width : Nat) (word : Int) (native : width = 32 ∨ width = 64) :
    let signed := (BitVec.ofInt width word).toInt
    ∃ bytes, CanonicalDigits 10 signed.natAbs bytes ∧
      integerItoa width word = some (if signed < 0 then 45 :: bytes else bytes) :=
  publicItoa_decimal width word native

theorem integerAppendUint_valid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (geometry : buf.length ≤ (buf.cells.getD []).length) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, CanonicalDigits base.toNat word.toNat bytes ∧
      let old := buf.cells.getD []
      let fits := buf.length + bytes.length ≤ old.length
      integerAppendUint buf word base =
        ⟨some (old.take buf.length ++ bytes),
         if fits then backingAfterWrite buf bytes else buf.cells, decide fits, false⟩ :=
  publicAppendUint_valid buf word base geometry lo hi

theorem integerAppendUint_invalid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (invalid : base < 2 ∨ 36 < base) :
    integerAppendUint buf word base = ⟨none, buf.cells, false, true⟩ :=
  publicAppendUint_invalid buf word base invalid

theorem integerAppendInt_valid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (geometry : buf.length ≤ (buf.cells.getD []).length) (lo : 2 ≤ base) (hi : base ≤ 36) :
    ∃ bytes, CanonicalDigits base.toNat word.toInt.natAbs bytes ∧
      let sign := if word.toInt < 0 then [45] else []
      let old := buf.cells.getD []
      let fits := buf.length + (sign ++ bytes).length ≤ old.length
      integerAppendInt buf word base =
        ⟨some (old.take buf.length ++ sign ++ bytes),
         if fits then backingAfterWrite buf (sign ++ bytes)
         else if buf.length + sign.length ≤ old.length then backingAfterWrite buf sign
         else buf.cells, decide fits, false⟩ :=
  publicAppendInt_valid buf word base geometry lo hi

theorem integerAppendInt_invalid (buf : FormatBuffer) (word : BitVec 64) (base : Int)
    (invalid : base < 2 ∨ 36 < base) :
    let old := buf.cells.getD []
    integerAppendInt buf word base =
      ⟨none, if word.toInt < 0 ∧ buf.length < old.length
             then backingAfterWrite buf [45] else buf.cells, false, true⟩ :=
  publicAppendInt_invalid buf word base invalid

end GoLean.Strconv
