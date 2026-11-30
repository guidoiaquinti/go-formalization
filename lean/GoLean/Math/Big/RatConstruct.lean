namespace GoLean.Math.Big

/-- Zero denominator represents the uninitialized Go zero value. -/
structure RatValue where
  numerator : Int
  denominator : Nat

structure RatUpdate where
  state : RatValue
  failed : Bool

private def canonical (a b : Int) : RatValue :=
  let divisor := Nat.gcd a.natAbs b.natAbs
  let magnitude := Int.ofNat (a.natAbs / divisor)
  let numerator := if (a < 0) != (b < 0) then -magnitude else magnitude
  ⟨numerator, b.natAbs / divisor⟩

/-- Go sets the numerator sign before it tests a zero denominator. -/
def ratSetFrac (old : RatValue) (a b : Int) : RatUpdate :=
  if b = 0 then
    let magnitude := Int.ofNat old.numerator.natAbs
    ⟨{old with numerator := if a < 0 then -magnitude else magnitude}, true⟩
  else ⟨canonical a b, false⟩

/-- The int64 overload tests the zero denominator before changing the receiver. -/
def ratSetFrac64 (old : RatValue) (a b : BitVec 64) : RatUpdate :=
  if b = 0 then ⟨old, true⟩ else ⟨canonical a.toInt b.toInt, false⟩

def newRat (a b : BitVec 64) : RatUpdate := ratSetFrac64 ⟨0, 0⟩ a b

def ratSetInt (x : Int) : RatValue := ⟨x, 1⟩
def ratSetInt64 (x : BitVec 64) : RatValue := ratSetInt x.toInt
def ratSetUint64 (x : BitVec 64) : RatValue := ratSetInt x.toNat

def ratSign (x : RatValue) : Int :=
  if x.numerator < 0 then -1 else if x.numerator = 0 then 0 else 1

def ratIsInt (x : RatValue) : Bool := x.denominator == 0 || x.denominator == 1

theorem ratSetFrac_zeroWritesSign :
    (ratSetFrac ⟨7, 9⟩ (-1) 0).state.numerator = -7 ∧
    (ratSetFrac ⟨7, 9⟩ (-1) 0).failed = true := ⟨rfl, rfl⟩

theorem ratSetFrac64_zeroPreserves (old : RatValue) (a : BitVec 64) :
    ratSetFrac64 old a 0 = ⟨old, true⟩ := rfl

theorem newRat_reduces : (newRat 4 6).state.numerator = 2 ∧
    (newRat 4 6).state.denominator = 3 := ⟨rfl, rfl⟩

theorem ratSetInt_integral (x : Int) : (ratSetInt x).denominator = 1 := rfl

theorem ratSetInt64_signed (x : BitVec 64) : (ratSetInt64 x).numerator = x.toInt := rfl

theorem ratSetUint64_unsigned (x : BitVec 64) : (ratSetUint64 x).numerator = x.toNat := rfl

theorem ratSign_zero : ratSign ⟨0, 0⟩ = 0 := rfl
theorem ratIsInt_zero : ratIsInt ⟨0, 0⟩ = true := rfl

end GoLean.Math.Big
