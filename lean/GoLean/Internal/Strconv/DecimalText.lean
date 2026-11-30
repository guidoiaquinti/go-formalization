namespace GoLean.Internal.Strconv.DecimalText

structure Decimal where
  digits : List Nat
  count : Nat
  point : Int
  negative : Bool
  truncated : Bool

/-- Go 1.27.0 internal/strconv/decimal.go:61–66. The selected writable
window has the requested length and shares the backing list. -/
def digitZero (backing : List Nat) (start length : Nat) : Nat × List Nat :=
  (length, backing.take start ++ List.replicate length 48 ++ backing.drop (start + length))

/-- Go 1.27.0 internal/strconv/decimal.go:22–59. -/
def decimalString (number : Decimal) : List Nat :=
  let visible := number.digits.take number.count
  if number.count == 0 then [48]
  else if number.point ≤ 0 then
    [48, 46] ++ List.replicate (-number.point).toNat 48 ++ visible
  else if number.point < Int.ofNat number.count then
    visible.take number.point.toNat ++ [46] ++ visible.drop number.point.toNat
  else visible ++ List.replicate (number.point.toNat - number.count) 48

private def trimCount : Nat → List Nat → Nat
  | count, 48 :: tail => trimCount (count - 1) tail
  | count, _ => count

/-- Go 1.27.0 internal/strconv/decimal.go:71–78. The digit array and
the sign and truncation flags are preserved. -/
def trim (number : Decimal) : Decimal :=
  let count := trimCount number.count (number.digits.take number.count).reverse
  { number with count, point := if count == 0 then 0 else number.point }

theorem digitZero_window (backing : List Nat) (start length : Nat)
    (within : start ≤ backing.length) :
    (digitZero backing start length).1 = length ∧
      ((digitZero backing start length).2.drop start).take length = List.replicate length 48 := by
  have boundary : (backing.take start).length = start := by simp [Nat.min_eq_left within]
  constructor
  · rfl
  · unfold digitZero
    dsimp
    rw [List.append_assoc, List.drop_left' boundary]
    simp

theorem decimalString_empty (number : Decimal) (empty : number.count = 0) :
    decimalString number = [48] := by simp [decimalString, empty]

theorem trim_preservesStorage (number : Decimal) :
    (trim number).digits = number.digits ∧ (trim number).negative = number.negative ∧
      (trim number).truncated = number.truncated := ⟨rfl, rfl, rfl⟩

private theorem trimCount_zeros (count : Nat) :
    trimCount count (List.replicate count 48) = 0 := by
  induction count with
  | zero => rfl
  | succ count ih => simpa [List.replicate_succ, trimCount] using ih

theorem trim_zero (number : Decimal)
    (zero : number.digits.take number.count = List.replicate number.count 48) :
    (trim number).count = 0 ∧ (trim number).point = 0 := by
  simp [trim, zero, trimCount_zeros]

end GoLean.Internal.Strconv.DecimalText
