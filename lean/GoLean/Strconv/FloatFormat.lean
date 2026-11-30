import GoLean.Strconv.FloatText
import GoLean.Strconv.ScaleHelpers
import GoLean.Internal.Strconv.DecimalRound
import GoLean.Internal.Strconv.FloatRead

namespace GoLean.Strconv.FloatFormat

open FloatText (Bytes fmtB fmtX fmtEFG)
open ScaleHelpers (Word prescale uscale unmin floor ceil round nudge)
open GoLean.Internal.Strconv
open GoLean.Math.Big.RatIEEE (quotToFloat32)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

private def digitize (word : Word) : Bytes :=
  (GoLean.Strconv.integerFormatUint word 10).getD []

private def log2Pow10 := GoLean.Strconv.FormatHelpers.log2Pow10
private def log10Pow2 := GoLean.Strconv.FormatHelpers.log10Pow2

private def div10 (word : Word) : Word := (ScaleHelpers.div word 10).getD 0

private def cut (word : Word) : Nat → Word
  | 0 => word
  | n+1 => cut (div10 word) n

/-- Go 1.27.0 internal/strconv/uscale.go:87–106.
The input mantissa is left-normalized and the requested digit count is 1–18. -/
def fixedWidthFloat (m : Word) (e : Int) (n : Nat) (prec : Int) (format : Nat) :
    Word × Int :=
  let p := Int.ofNat n - 1 - log10Pow2 (e + 63)
  match prescale e p (log2Pow10 p) with
  | none => (0, 0)
  | some pre =>
    let u := uscale m pre
    let carry := u ≥ unmin (BitVec.ofNat 64 (10^n))
    let u := if carry then div10 u else u
    let p := if carry then p-1 else p
    let remove := if format == 102 then (p-prec).toNat else 0
    (round (cut u remove), Int.ofNat remove - p)

private def shortParameters (m : Word) (e : Int) (narrow : Bool) :=
  let mantBits := if narrow then 23 else 52
  let minExp : Int := if narrow then -189 else -1085
  let z := 63 - mantBits + (minExp - e).toNat
  let skewed := m == 0x8000000000000000 && e > minExp
  let position := e + Int.ofNat z
  let p := -(if skewed then ScaleHelpers.skewed position else log10Pow2 position)
  let minimum := m - ((1 : Word) <<< (if skewed then z-2 else z-1))
  let maximum := m + ((1 : Word) <<< (z-1))
  let odd := Int.ofNat ((m >>> z).toNat % 2)
  (p, minimum, maximum, odd)

/-- Go 1.27.0 internal/strconv/uscale.go:169–218.
The input mantissa is the nonzero normalized finite floating-point carrier. -/
def shortFloat (m : Word) (e : Int) (narrow : Bool) : Word × Int :=
  let (p, minimum, maximum, odd) := shortParameters m e narrow
  match prescale e p (log2Pow10 p) with
  | none => (0,0)
  | some pre =>
    let first := ceil (nudge (uscale minimum pre) odd)
    let last := floor (nudge (uscale maximum pre) (-odd))
    let candidate := last / 10
    if candidate * 10 ≥ first then (candidate, 1-p)
    else if first < last then (round (uscale m pre), -p)
    else (first, -p)

private def stateDigits (word : Word) (power : Int) : Bytes × Int :=
  if word == 0 then ([],0)
  else
    let digits := digitize word
    ((digits.reverse.dropWhile (· == 48)).reverse, Int.ofNat digits.length + power)

structure Binary where
  negative : Bool
  mantissa : Nat
  boundExponent : Int
  infinity : Bool
  nan : Bool

private def parts (bits : Nat) (mantBits expBits : Nat) (bias : Int) : Binary :=
  let fraction := bits % 2^mantBits
  let exp := bits / 2^mantBits % 2^expBits
  let special := exp + 1 == 2^expBits
  ⟨bits ≥ 2^(mantBits+expBits),
    if exp == 0 then fraction else fraction + 2^mantBits,
    Int.ofNat (max 1 exp) + bias, special && fraction == 0, special && fraction != 0⟩

private def formatBits (dst : Bytes) (bits : Nat) (format : Nat) (prec : Int) (narrow : Bool) : Bytes :=
  let (mantBits, expBits, bias) : Nat × Nat × Int := if narrow then (23,8,-127) else (52,11,-1023)
  let x := parts bits mantBits expBits bias
  let raw := BitVec.ofNat 64 x.mantissa
  let neg := x.negative
  let exponent := x.boundExponent
  if x.nan then dst ++ ascii "NaN"
  else if x.infinity then dst ++ ascii (if neg then "-Inf" else "+Inf")
  else if format == 98 then fmtB dst neg raw (exponent - Int.ofNat mantBits)
  else if format == 120 || format == 88 then fmtX dst prec format neg raw exponent mantBits
  else if x.mantissa == 0 then fmtEFG dst neg [] 0 prec format (prec < 0)
  else
    let shift := 63 - x.mantissa.log2
    let normalized := raw <<< shift
    let power := exponent - Int.ofNat (shift + mantBits)
    if prec < 0 then
      let (w,p) := shortFloat normalized power narrow
      let (digits,dp) := stateDigits w p
      let nd := Int.ofNat digits.length
      let precision := if format == 101 || format == 69 then max 0 (nd-1)
        else if format == 102 then max 0 (nd-dp)
        else if format == 103 || format == 71 then nd
        else prec
      fmtEFG dst neg digits dp precision format true
    else
      let general := format == 103 || format == 71
      let scientific := format == 101 || format == 69
      let precision := if general && prec == 0 then 1 else prec
      let count := if format == 102 then
          if exponent ≥ 0 then 1 + log10Pow2 (1+exponent) + prec
          else 1 + prec - log10Pow2 (-exponent)
        else if scientific then prec+1 else if general then precision else 1
      if count ≤ 18 then
        if count ≤ 0 then fmtEFG dst neg [] 0 precision format false
        else
          let (word,p) := fixedWidthFloat normalized power count.toNat precision format
          let (digits,dp) := stateDigits word p
          fmtEFG dst neg digits dp precision format false
      else
        let zero : DecimalText.Decimal := ⟨[],0,0,false,false⟩
        let assigned := DecimalRound.assign zero raw
        let scaled := DecimalScale.shift assigned 64 (exponent - Int.ofNat mantBits)
        let roundAt := if scientific then precision+1
          else if format == 102 then scaled.point+precision else precision
        let rounded := if scientific || format == 102 || general then
            DecimalRound.round scaled roundAt else scaled
        fmtEFG dst neg (rounded.digits.take rounded.count) rounded.point precision format false

-- Go 1.27.0 internal/strconv/ftoa.go:87–345.
def ftoa32 (dst : Bytes) (bits : BitVec 32) (format : Nat) (precision : Int) :=
  formatBits dst bits.toNat format precision true

def ftoa64 (dst : Bytes) (bits : BitVec 64) (format : Nat) (precision : Int) :=
  formatBits dst bits.toNat format precision false

/-- Narrows the IEEE carrier before the binary32 formatting specialization. -/
def narrowWord (bits : BitVec 64) : BitVec 32 :=
  let f := parts bits.toNat 52 11 (-1023)
  let sign := if f.negative then 2^31 else 0
  if f.nan then 0x7fc00000
  else if f.infinity then BitVec.ofNat 32 (sign + 0x7f800000)
  else
    let e := f.boundExponent - 52
    let (out,_) := quotToFloat32 (f.mantissa * 2^e.toNat) (2^(-e).toNat)
    BitVec.ofNat 32 (sign + out)

/-- Go 1.27.0 internal/strconv/ftoa.go:69–77. -/
def appendFloat (dst : Bytes) (bits : BitVec 64) (format : Nat) (precision size : Int) :
    Except String Bytes :=
  if size == 32 then .ok (ftoa32 dst (narrowWord bits) format precision)
  else if size == 64 then .ok (ftoa64 dst bits format precision)
  else .error "strconv: illegal AppendFloat bitSize"

/-- Go 1.27.0 internal/strconv/ftoa.go:56–65. -/
def formatFloat (bits : BitVec 64) (format : Nat) (precision size : Int) : Except String Bytes :=
  match appendFloat [] bits format precision size with
  | .ok bytes => .ok bytes
  | .error _ => .error "strconv: illegal FormatFloat bitSize"

/-- Go 1.27.0 internal/strconv/ctoa.go:23–39. -/
def appendComplex (dst : Bytes) (re im : BitVec 64) (format : Nat) (precision size : Int) :
    Except String Bytes := do
  if size != 64 && size != 128 then throw "invalid bitSize"
  let real ← appendFloat (dst ++ [40]) re format precision (size / 2)
  let imaginary ← appendFloat [] im format precision (size / 2)
  let sign := if imaginary.head?.any (fun b => b == 43 || b == 45) then [] else [43]
  return real ++ sign ++ imaginary ++ [105,41]

/-- Go 1.27.0 internal/strconv/ctoa.go:14–17. -/
def formatComplex (re im : BitVec 64) (format : Nat) (precision size : Int) :=
  appendComplex [] re im format precision size

-- Go 1.27.0 strconv/number.go:161–163,189–197.
def publicAppendFloat := appendFloat
def publicFormatFloat := formatFloat
def publicFormatComplex := formatComplex

theorem fixedWidthFloat_generalPrecision (m : Word) (e : Int) (n : Nat) (prec : Int) :
    fixedWidthFloat m e n prec 103 = fixedWidthFloat m e n 0 103 := rfl

theorem shortFloat_coarser (m : Word) (e : Int) (narrow : Bool) (c : ScaleHelpers.Scaler)
    (h : let p := (shortParameters m e narrow).1; prescale e p (log2Pow10 p) = some c)
    (fits : let (_, minimum, maximum, odd) := shortParameters m e narrow
            (floor (nudge (uscale maximum c) (-odd)) / 10) * 10 ≥
              ceil (nudge (uscale minimum c) odd)) :
    shortFloat m e narrow =
      let (p, _, maximum, odd) := shortParameters m e narrow
      (floor (nudge (uscale maximum c) (-odd)) / 10, 1-p) := by
  cases parameters : shortParameters m e narrow with
  | mk p rest =>
    obtain ⟨minimum, maximum, odd⟩ := rest
    simp only [parameters] at h fits
    simp only [shortFloat, parameters, h, ite_eq_left fits]

theorem ftoa32_nan (dst : Bytes) (format : Nat) (precision : Int) :
    ftoa32 dst 0x7fc00000 format precision = dst ++ ascii "NaN" := rfl

theorem ftoa64_nan (dst : Bytes) (format : Nat) (precision : Int) :
    ftoa64 dst 0x7ff8000000000000 format precision = dst ++ ascii "NaN" := rfl

theorem appendFloat_badWidth (dst : Bytes) (bits : BitVec 64) (format : Nat) (precision : Int) :
    appendFloat dst bits format precision 16 = .error "strconv: illegal AppendFloat bitSize" := rfl

theorem formatFloat_badWidth (bits : BitVec 64) (format : Nat) (precision : Int) :
    formatFloat bits format precision 16 = .error "strconv: illegal FormatFloat bitSize" := rfl

theorem appendComplex_badWidth (dst : Bytes) (re im : BitVec 64) (format : Nat) (precision : Int) :
    appendComplex dst re im format precision 32 = .error "invalid bitSize" := rfl

theorem formatComplex_badWidth (re im : BitVec 64) (format : Nat) (precision : Int) :
    formatComplex re im format precision 32 = .error "invalid bitSize" := rfl

theorem publicAppendFloat_same (dst : Bytes) (bits : BitVec 64) (f : Nat) (p w : Int) :
    publicAppendFloat dst bits f p w = appendFloat dst bits f p w := rfl

theorem publicFormatFloat_same (bits : BitVec 64) (f : Nat) (p w : Int) :
    publicFormatFloat bits f p w = formatFloat bits f p w := rfl

theorem publicFormatComplex_same (re im : BitVec 64) (f : Nat) (p w : Int) :
    publicFormatComplex re im f p w = formatComplex re im f p w := rfl

end GoLean.Strconv.FloatFormat
