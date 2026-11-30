import GoLean.Strconv.FormatHelpers

namespace GoLean.Strconv.ScaleHelpers

abbrev Word := BitVec 64

/-- Go 1.27.0 internal/strconv/uscale.go:53–58,162–164. -/
def floor (u : Word) : Word := u >>> 2
def roundHalfDown (u : Word) : Word := (u + 1) >>> 2
def round (u : Word) : Word := (u + 1 + ((u >>> 2) &&& 1)) >>> 2
def roundHalfUp (u : Word) : Word := (u + 2) >>> 2
def ceil (u : Word) : Word := (u + 3) >>> 2
def nudge (u : Word) (delta : Int) : Word := u + BitVec.ofInt 64 delta
def unmin (u : Word) : Word := (u <<< 2) - 2

/-- Go 1.27.0 internal/strconv/uscale.go:60–63. None denotes a zero-divisor panic. -/
def div (u d : Word) : Option Word :=
  if d == 0 then none else
  some ((u / d) ||| (u &&& 1) ||| if u % d != 0 then 1 else 0)

/-- Go 1.27.0 internal/strconv/uscale.go:65–67. None denotes a negative-shift panic. -/
def rsh (u : Word) (shift : Int) : Option Word :=
  if shift < 0 then none else
  let s := shift.toNat
  some ((u >>> s) ||| (u &&& 1) ||| if (u &&& (((1 : Word) <<< s) - 1)) != 0 then 1 else 0)

/-- Go 1.27.0 internal/strconv/uscale.go:220–222. -/
def skewed (e : Int) : Int := (e * 631305 - 261663) / 2^21

/-- Go 1.27.0 internal/strconv/uscale.go:24–32. The result carries the raw
float bits and whether the operation returns ErrRange. -/
def pack64 (m : Word) (e : Int) : Word × Bool :=
  if !m.getLsbD 52 then (m, false)
  else if e ≥ 972 then (m &&& 0x8000000000000000 ||| 0x7ff0000000000000, true)
  else ((m &&& ~~~((1 : Word) <<< 52)) ||| (BitVec.ofInt 64 (1075 + e) <<< 52), false)

/-- Go 1.27.0 internal/strconv/uscale.go:37–45. -/
def pack32 (m : BitVec 32) (e : Int) : BitVec 32 × Bool :=
  if !m.getLsbD 23 then (m, false)
  else if e ≥ 105 then (m &&& 0x80000000 ||| 0x7f800000, true)
  else ((m &&& ~~~((1 : BitVec 32) <<< 23)) ||| (BitVec.ofInt 32 (150 + e) <<< 23), false)

structure Scaler where
  high : Word
  low : Word
  shift : Int
  deriving DecidableEq

private def normalizedPower (exp : Int) : Word × Word :=
  let d := 10 ^ exp.natAbs
  let numerator := if exp < 0 then 1 else d
  let denominator := if exp < 0 then d else 1
  let gain := 127 - FormatHelpers.log2Pow10 exp
  let numerator := numerator * 2 ^ gain.toNat
  let denominator := denominator * 2 ^ (-gain).toNat
  let mantissa := (numerator + denominator - 1) / denominator
  ((BitVec.ofNat 64 ((mantissa + 2^64 - 1) / 2^64)), -BitVec.ofNat 64 mantissa)

private def powers : Array (Word × Word) :=
  ((List.range 696).map (fun n => normalizedPower (Int.ofNat n - 348))).toArray

/-- Go 1.27.0 internal/strconv/uscale.go:246–250 and pow10gen.go:32–66.
The table is generated from ceiling-rounded, normalized rational powers. -/
def prescale (e p lp : Int) : Option Scaler :=
  if p < -348 then none else
  (powers[(p+348).toNat]?).map fun (hi, lo) => ⟨hi, lo, -(e + lp + 3)⟩

/-- Go 1.27.0 internal/strconv/uscale.go:258–268. -/
def uscale (x : Word) (c : Scaler) : Word :=
  let product := x.zeroExtend 128 * c.high.zeroExtend 128
  let hi := (product >>> 64).truncate 64
  let mid := product.truncate 64
  let s := (c.shift % 64).toNat
  if (hi >>> s) <<< s != hi then (hi >>> s) ||| 1
  else
    let product2 := x.zeroExtend 128 * c.low.zeroExtend 128
    let mid2 := (product2 >>> 64).truncate 64
    let adjusted := hi - if mid < mid2 then 1 else 0
    (adjusted >>> s) ||| if mid - mid2 > 1 then 1 else 0

theorem floor_fraction : floor 6 = 1 := rfl
theorem roundHalfDown_tie : roundHalfDown 6 = 1 := rfl
theorem round_tieEven : round 6 = 2 ∧ round 10 = 2 := by decide
theorem roundHalfUp_tie : roundHalfUp 6 = 2 := rfl
theorem ceil_fraction : ceil 5 = 2 := rfl
theorem nudge_zero (u : Word) : nudge u 0 = u := by simp [nudge]
theorem unmin_one : unmin 1 = 2 := rfl
theorem div_zero (u : Word) : div u 0 = none := rfl
theorem rsh_negative (u : Word) (shift : Int) (h : shift < 0) : rsh u shift = none := by
  simp [rsh, h]

theorem skewed_zero : skewed 0 = -1 := rfl
theorem pack64_overflow : pack64 0x10000000000000 972 = (0x7ff0000000000000, true) := by decide
theorem pack32_overflow : pack32 0x800000 105 = (0x7f800000, true) := by decide

theorem prescale_belowTable (e p lp : Int) (h : p < -348) : prescale e p lp = none := by
  simp [prescale, h]

theorem uscale_zero (c : Scaler) : uscale 0 c = 0 := by simp [uscale]

end GoLean.Strconv.ScaleHelpers
