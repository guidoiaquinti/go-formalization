import GoLean.Strconv.IntegerFormat

namespace GoLean.Strconv.FormatHelpers

/-- Go 1.27.0 internal/strconv/uscale.go:69–73. -/
def log10Pow2 (x : Int) : Int := x * 78913 / 2^18

/-- Go 1.27.0 internal/strconv/uscale.go:75–79. -/
def log2Pow10 (x : Int) : Int := x * 108853 / 2^15

/-- Go 1.27.0 internal/strconv/uscale.go:81–85,287–290. -/
def numDigits (word : BitVec 64) : Nat :=
  let n := word.toNat
  let bits := if n == 0 then 0 else n.log2 + 1
  let nd := (log10Pow2 (Int.ofNat bits)).toNat
  nd + if 10^nd ≤ n then 1 else 0

private def pair (n : Nat) : List Nat := [48 + n / 10, 48 + n % 10]

/-- Go 1.27.0 internal/strconv/itoa.go:153–175. None projects a bounds panic. -/
def small (n : Int) : Option (List Nat) :=
  if n < 0 || n ≥ 100 then none
  else if n < 10 then some [48 + n.toNat] else some (pair n.toNat)

private def fill8 : Nat → Nat → Nat → List Nat → List Nat
  | 0, _, _, digits => digits
  | fuel + 1, width, word, digits =>
    if width < 8 then
      let x := word % 2^32
      let (x, width, digits) :=
        if width ≥ 4 then
          let rest := x % 10000
          (x / 10000, width - 4, pair (rest / 100) ++ pair (rest % 100) ++ digits)
        else (x, width, digits)
      let (x, width, digits) :=
        if width ≥ 2 then (x / 100, width - 2, pair (x % 100) ++ digits)
        else (x, width, digits)
      if width > 0 then ((48 + x) % 256) :: digits else digits
    else
      let rest := word % 100000000
      let upper := rest / 10000
      let lower := rest % 10000
      let suffix := pair (upper / 100) ++ pair (upper % 100) ++
        pair (lower / 100) ++ pair (lower % 100) ++ digits
      fill8 fuel (width - 8) (word / 100000000) suffix

/-- Go 1.27.0 internal/strconv/itoa.go:194–231. -/
def formatBase10 (word : BitVec 64) (width : Nat) : List Nat :=
  fill8 (width / 8 + 1) width word.toNat []

/-- Go 1.27.0 internal/strconv/itoa.go:182–190. None projects a slice-bounds panic. -/
def runtimeFormatBase10 (input : List Nat) (word : BitVec 64) : Option (Nat × List Nat) :=
  let n := numDigits (word ||| 1)
  if n > input.length then none
  else
    let prefixLength := input.length - n
    some (prefixLength, input.take prefixLength ++ formatBase10 word n)

/-- Go 1.27.0 internal/strconv/uscale.go:270–283.
The written bytes are preserved, including trailing zeros. -/
def setDigits (input : List Nat) (word : BitVec 64) (scale : Int) (nd : Nat) : Int × Nat × List Nat :=
  if nd > input.length then (0, nd, input)
  else
    let digits := formatBase10 word nd
    let trimmed := digits.reverse.dropWhile (· == 48)
    (Int.ofNat nd + scale, trimmed.length, digits ++ input.drop nd)

structure FormatBitsResult where
  output : Option (List Nat)
  text : List Nat
  backing : Option (List Nat)
  reused : Bool
  deriving DecidableEq

/-- Go 1.27.0 internal/strconv/itoa.go:91–150.
Reuses the unsigned-radix digit projection from IntegerFormat. The
negative flag negates the 64-bit input before formatting its magnitude. -/
def formatBits (buf : FormatBuffer) (word : BitVec 64) (base : Int) (neg appendMode : Bool) :
    Option FormatBitsResult := do
  if base = 10 then none else
  let digits ← integerFormatUint (if neg then -word else word) base
  let text := if neg then 45 :: digits else digits
  if !appendMode then return ⟨none, text, buf.cells, false⟩
  let old := buf.cells.getD []
  let out := old.take buf.length ++ text
  let reused := out.length ≤ old.length
  let backing := if reused then buf.cells.map (fun _ => out ++ old.drop out.length) else buf.cells
  return ⟨some out, [], backing, reused⟩

theorem log10Pow2_zero : log10Pow2 0 = 0 := rfl
theorem log2Pow10_negativeOne : log2Pow10 (-1) = -4 := rfl
theorem numDigits_zero : numDigits 0 = 0 := rfl
theorem small_ninetyNine : small 99 = some [57, 57] := rfl
theorem formatBase10_zeroWidth : formatBase10 0 0 = [] := rfl

theorem runtimeFormatBase10_zero (input : List Nat) (fits : input.length ≥ 1) :
    runtimeFormatBase10 input 0 = some (input.length - 1, input.take (input.length - 1) ++ [48]) := by
  have h : ¬ input.length < 1 := Nat.not_lt.mpr fits
  change (if 1 > input.length then none else _) = _
  simp [h]
  have digits : numDigits (1#64) = 1 := by decide
  have formatted : formatBase10 (0#64) 1 = [48] := by decide
  simp only [digits, formatted, and_self]

theorem setDigits_tooWide (input : List Nat) (word : BitVec 64) (scale : Int)
    (nd : Nat) (h : nd > input.length) : setDigits input word scale nd = (0, nd, input) := by
  simp [setDigits, h]

theorem formatBits_decimal (buf : FormatBuffer) (word : BitVec 64) (neg appendMode : Bool) :
    formatBits buf word 10 neg appendMode = none := rfl

end GoLean.Strconv.FormatHelpers
