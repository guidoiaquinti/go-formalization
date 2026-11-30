import GoLean.Internal.Strconv.DecimalText
import GoLean.Math.Big.DecimalRound
import GoLean.Strconv.IntegerFormat

namespace GoLean.Internal.Strconv.DecimalRound

open GoLean.Internal.Strconv.DecimalText (Decimal trim)

/-- Go 1.27.0 internal/strconv/decimal.go:81–103. The shared unsigned
formatter computes the same base-10 digit sequence as reverse-and-copy. -/
def assign (number : Decimal) (value : BitVec 64) : Decimal :=
  let digits := if value == 0 then [] else (GoLean.Strconv.integerFormatUint value 10).getD []
  trim { number with
    digits := digits ++ number.digits.drop digits.length
    count := digits.length
    point := Int.ofNat digits.length }

private def canRound (number : Decimal) (count : Int) : Bool :=
  0 ≤ count && count.toNat < number.count

/-- Go 1.27.0 internal/strconv/decimal.go:335–351. -/
def shouldRoundUp (number : Decimal) (count : Int) : Bool :=
  if canRound number count then
    let i := count.toNat
    let digit := number.digits[i]?.getD 48
    if digit == 53 && i + 1 == number.count then
      number.truncated || (i > 0 && (number.digits[i-1]?.getD 48 - 48) % 2 != 0)
    else digit ≥ 53
  else false

/-- Go 1.27.0 internal/strconv/decimal.go:366–373. -/
def roundDown (number : Decimal) (count : Int) : Decimal :=
  if canRound number count then trim { number with count := count.toNat } else number

/-- Go 1.27.0 internal/strconv/decimal.go:375–395. The reverse carry
and the decimal-point update are shared with math/big's decimal model. -/
def roundUp (number : Decimal) (count : Int) : Decimal :=
  let rounded := GoLean.Math.Big.DecimalRound.roundUp
    ⟨number.digits, number.count, number.point⟩ count
  { number with digits := rounded.backing, count := rounded.used, point := rounded.exponent }

/-- Go 1.27.0 internal/strconv/decimal.go:354–363. -/
def round (number : Decimal) (count : Int) : Decimal :=
  if canRound number count then
    if shouldRoundUp number count then roundUp number count else roundDown number count
  else number

/-- Go 1.27.0 internal/strconv/decimal.go:399–415. The unsigned arithmetic
preserves wrap when exactly 20 integer digits exceed the word range. -/
def roundedInteger (number : Decimal) : BitVec 64 :=
  if number.point > 20 then 0xffffffffffffffff
  else
    let point := number.point.toNat
    let digits := number.digits.take (min point number.count)
    let prefixValue := digits.foldl (fun (n : BitVec 64) d => n * 10 + BitVec.ofNat 64 (d - 48)) 0
    let scaled := prefixValue * BitVec.ofNat 64 (10^(point - digits.length))
    if shouldRoundUp number number.point then scaled + 1 else scaled

theorem assign_zero (number : Decimal) :
    (assign number 0).digits = number.digits ∧
      (assign number 0).count = 0 ∧ (assign number 0).point = 0 := ⟨rfl, rfl, rfl⟩

theorem shouldRoundUp_midpoint (point : Int) (extra : List Nat) (truncated : Bool) :
    shouldRoundUp ⟨50 :: 53 :: extra, 2, point, false, truncated⟩ 1 = truncated := by
  cases truncated <;> simp +decide [shouldRoundUp, canRound]

theorem roundDown_cutZero (digits : List Nat) (point : Int) (count : Nat) (flag : Bool) :
    roundDown ⟨digits, count + 1, point, false, flag⟩ 0 = ⟨digits, 0, 0, false, flag⟩ := by
  simp [roundDown, canRound]
  rfl

theorem roundUp_carry (point : Int) (extra : List Nat) (flag : Bool) :
    roundUp ⟨57 :: 57 :: 53 :: extra, 3, point, false, flag⟩ 2 =
      ⟨49 :: 57 :: 53 :: extra, 1, point + 1, false, flag⟩ := rfl

theorem round_oddMidpoint (point : Int) (extra : List Nat) :
    round ⟨51 :: 53 :: extra, 2, point, false, false⟩ 1 =
      ⟨52 :: 53 :: extra, 1, point, false, false⟩ := by
  simp +decide [round, canRound, shouldRoundUp]
  rfl

theorem roundedInteger_sentinel (number : Decimal) (wide : 20 < number.point) :
    roundedInteger number = 0xffffffffffffffff := by simp [roundedInteger, wide]

end GoLean.Internal.Strconv.DecimalRound
