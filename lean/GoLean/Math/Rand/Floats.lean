namespace GoLean.Math.Rand

private def roundedWord (precision word : Nat) : Nat :=
  let step := 2 ^ (word.log2 + 1 - precision)
  let q := word / step
  let r := word % step
  if 2 * r > step || (2 * r == step && q % 2 == 1) then
    (q + 1) * step
  else q * step

/-- Pack an exactly representable nonnegative integer scaled by 2⁻⁶³.
For nonzero source words both target formats are in the normal range. -/
private def floatBits (fraction bias word : Nat) : Nat :=
  if word == 0 then 0
  else
    let exponent := word.log2
    let significand := word * 2 ^ (fraction - exponent) / 2 ^ (exponent - fraction)
    (bias + exponent - 63) * 2 ^ fraction + significand - 2 ^ fraction

abbrev FloatResult := Option Nat × Nat

/-- Go 1.27.0, src/math/rand/rand.go:189–211. The initial float64 conversion
and exact power-of-two scale produce the IEEE binary64 bits. Retry on one.
An exhausted script represents a panic on the next source call. -/
def randFloat64 : List Nat → FloatResult
  | [] => (none, 1)
  | word :: rest =>
    let rounded := roundedWord 53 word
    if rounded == 2^63 then
      let (value, pulls) := randFloat64 rest
      (value, pulls + 1)
    else (some (floatBits 52 1023 rounded), 1)

/-- Go 1.27.0, src/math/rand/rand.go:215–225. Round to binary64 first, then
binary32. The two retry stages are combined into one recursion over draws,
with the narrowing conversion skipped when the binary64 stage retries. -/
def randFloat32 : List Nat → FloatResult
  | [] => (none, 1)
  | word :: rest =>
    let rounded64 := roundedWord 53 word
    let rounded32 := roundedWord 24 rounded64
    if rounded64 == 2^63 || rounded32 == 2^63 then
      let (value, pulls) := randFloat32 rest
      (value, pulls + 1)
    else (some (floatBits 23 127 rounded32), 1)

theorem randFloat64_lastBelowOne :
    randFloat64 [2^63 - 513] = (some 0x3fefffffffffffff, 1) := by decide

theorem randFloat64_retryTie (rest : List Nat) :
    randFloat64 ((2^63 - 512) :: rest) =
      let (value, pulls) := randFloat64 rest
      (value, pulls + 1) := by
  have roundTie : roundedWord 53 (2^63 - 512) = 2^63 := by decide
  simp [randFloat64, roundTie]

theorem randFloat32_lastBelowOne :
    randFloat32 [2^63 - 2^38 - 513] = (some 0x3f7fffff, 1) := by decide

theorem randFloat32_retryDoubleTie (rest : List Nat) :
    randFloat32 ((2^63 - 2^38 - 512) :: rest) =
      let (value, pulls) := randFloat32 rest
      (value, pulls + 1) := by
  have round64 : roundedWord 53 (2^63 - 2^38 - 512) = 2^63 - 2^38 := by decide
  have round32 : roundedWord 24 (2^63 - 2^38) = 2^63 := by decide
  simp [randFloat32, round64, round32]

theorem randFloat32_retryBothStages :
    randFloat32 [2^63 - 1, 2^63 - 2^38, 1] = (some 0x20000000, 3) := by decide

end GoLean.Math.Rand
