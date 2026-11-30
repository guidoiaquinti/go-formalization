import GoLean.Internal.Strconv.FloatPrefix
import GoLean.Internal.Strconv.DecimalScale
import GoLean.Math.Big.RatIEEE
import GoLean.Strconv.ParseIntegers
import GoLean.Strconv.ScaleHelpers

namespace GoLean.Internal.Strconv.FloatRead

open GoLean.Internal.Strconv (special)
open GoLean.Math.Big.RatIEEE (quotToFloat32 quotToFloat64)
open GoLean.Strconv.ScaleHelpers (prescale uscale unmin pack32 pack64 round)

structure Read where
  mantissa : Nat := 0
  exponent : Int := 0
  negative : Bool := false
  truncated : Bool := false
  hex : Bool := false
  consumed : Nat := 0
  ok : Bool := false
  deriving DecidableEq

private def sign (input : List Nat) : Bool × Nat × List Nat :=
  match input with
  | 43 :: tail => (false, 1, tail)
  | 45 :: tail => (true, 1, tail)
  | _ => (false, 0, input)

private def digit (b : Nat) : Bool := 48 ≤ b && b ≤ 57
private def lower (b : Nat) : Nat := b ||| 32

structure Mantissa where
  value : Nat := 0
  total : Nat := 0
  kept : Nat := 0
  point : Int := 0
  dotted : Bool := false
  anyDigit : Bool := false
  truncated : Bool := false
  separator : Bool := false

private def scanMantissa (base maxDigits : Nat) (m : Mantissa) :
    List Nat → Mantissa × List Nat
  | [] => (m, [])
  | b :: tail =>
    if b == 95 then scanMantissa base maxDigits {m with separator := true} tail
    else if b == 46 && !m.dotted then
      scanMantissa base maxDigits {m with dotted := true, point := Int.ofNat m.total} tail
    else
      let d := if digit b then b - 48
        else if base == 16 && 97 ≤ lower b && lower b ≤ 102 then lower b - 87
        else base
      if d ≥ base then (m, b :: tail)
      else if d == 0 && m.total == 0 then
        scanMantissa base maxDigits {m with point := m.point - 1, anyDigit := true} tail
      else
        let next := {m with total := m.total + 1, anyDigit := true}
        if m.kept < maxDigits then
          scanMantissa base maxDigits {next with value := base * m.value + d, kept := m.kept + 1} tail
        else scanMantissa base maxDigits {next with truncated := m.truncated || d != 0} tail

private def scanExponent (value : Nat) (separator : Bool) :
    List Nat → Nat × Bool × List Nat
  | [] => (value, separator, [])
  | b :: tail =>
    if digit b then scanExponent (if value < 10000 then 10 * value + b - 48 else value) separator tail
    else if b == 95 then scanExponent value true tail
    else (value, separator, b :: tail)

/-- Go 1.27.0 internal/strconv/atof.go:182–315. -/
def readFloat (input : List Nat) : Read :=
  let (negative, _, body) := sign input
  let hex := body.length > 2 && body.head? == some 48 && (body[1]?).any (fun b => lower b == 120)
  let raw := if hex then body.drop 2 else body
  let (m, rest) := scanMantissa (if hex then 16 else 10) (if hex then 16 else 19) {} raw
  let before : Read := ⟨m.value, 0, negative, m.truncated, hex, input.length - rest.length, false⟩
  if !m.anyDigit then before
  else
    let unit : Int := if hex then 4 else 1
    let point := (if m.dotted then m.point else Int.ofNat m.total) * unit
    let exponentByte := if hex then 112 else 101
    let finish := fun tail exponent separator =>
      let used := input.length - tail.length
      { before with
        consumed := used
        exponent := if m.value == 0 then 0 else point + exponent - Int.ofNat m.kept * unit
        ok := !separator || GoLean.Strconv.ParseIntegers.underscoreOK (input.take used) }
    if rest.head?.any (fun b => lower b == exponentByte) then
      let (negPower, _, next) := sign (rest.drop 1)
      if !next.head?.any digit then { before with consumed := input.length - next.length }
      else
        let (e, separators, tail) := scanExponent 0 m.separator next
        finish tail (if negPower then -Int.ofNat e else Int.ofNat e) separators
    else if hex then before else finish rest 0 m.separator

inductive Error where
  | ok | syntax | range
  deriving DecidableEq

private def fractionBits (narrow : Bool) : Nat := if narrow then 23 else 52
private def signBit (narrow negative : Bool) : Nat := if negative then 2^(if narrow then 31 else 63) else 0
private def infinity (narrow : Bool) : Nat := if narrow then 0x7f800000 else 0x7ff0000000000000
private def result (narrow negative : Bool) (value : Nat) : Nat × Error :=
  (value + signBit narrow negative, if value == infinity narrow then .range else .ok)

private def decimalValue (narrow negative : Bool) (mantissa : Nat) (e : Int) : Nat × Error :=
  if mantissa == 0 then result narrow negative 0
  else if e > 320 then result narrow negative (infinity narrow)
  else if Int.ofNat (toString mantissa).length + e < -350 then result narrow negative 0
  else
    let n := mantissa * 10^e.toNat
    let d := 10^(-e).toNat
    let bits := if narrow then (quotToFloat32 n d).1 else (quotToFloat64 n d).1
    result narrow negative bits

/-- Go 1.27.0 internal/strconv/atof.go:322–417.
Projects the final bit pattern of the bounded decimal fallback using
the exact rational quotient and IEEE rounding model. -/
def decimalFloatBits (d : DecimalText.Decimal) (narrow : Bool) : Nat × Error :=
  let digits := d.digits.take d.count
  let number := digits.foldl (fun n b => n * 10 + b - 48) 0
  decimalValue narrow d.negative number (d.point - Int.ofNat d.count)

private def exact (m : Nat) (e : Int) (neg narrow : Bool) : Nat × Bool :=
  let limit := if narrow then 10 else 22
  let budget := if narrow then 7 else 15
  if m ≥ 2^fractionBits narrow then (0,false)
  else if e > 0 && e ≤ Int.ofNat (limit + budget) then
    let extra := (e - Int.ofNat limit).toNat
    let adjusted := m * 10^extra
    if adjusted > 10^budget then ((decimalValue narrow neg adjusted 0).1,false)
    else ((decimalValue narrow neg m e).1,true)
  else if e ≤ 0 && e ≥ -Int.ofNat limit then ((decimalValue narrow neg m e).1, true)
  else ((decimalValue narrow neg m 0).1,false)

/-- Go 1.27.0 internal/strconv/atof.go:469–505. -/
def atof32exact (m : Nat) (e : Int) (negative : Bool) : Nat × Bool := exact m e negative true

/-- Go 1.27.0 internal/strconv/atof.go:442–466. -/
def atof64exact (m : Nat) (e : Int) (negative : Bool) : Nat × Bool := exact m e negative false

private def scaleInputs (d : BitVec 64) (p : Int) (narrow : Bool) :
    Nat × Int × Option GoLean.Strconv.ScaleHelpers.Scaler :=
  let b := if d == 0 then 0 else d.toNat.log2 + 1
  let lp := GoLean.Strconv.FormatHelpers.log2Pow10 p
  let e := min (if narrow then 149 else 1074) (Int.ofNat (fractionBits narrow + 1) - Int.ofNat b - lp)
  (b, e, prescale (e - Int.ofNat (64 - b)) p lp)

private def scaled (d : BitVec 64) (p : Int) (negative narrow : Bool) : Nat × Error :=
  let input := scaleInputs d p narrow
  match input.2.2 with
  | none => (0,.syntax)
  | some c =>
    if c.shift ≥ 64 then (signBit narrow negative, .ok)
    else
      let u := uscale (d <<< (64 - input.1)) c
      let shift := if u ≥ unmin (BitVec.ofNat 64 (2^(fractionBits narrow + 1))) then 1 else 0
      let u := (u >>> shift) ||| (u &&& 1)
      let e := Int.ofNat shift - input.2.1
      let bits := (round u).toNat + signBit narrow negative
      if narrow then
        let (v, overflow) := pack32 (BitVec.ofNat 32 bits) e
        (v.toNat, if overflow then .range else .ok)
      else
        let (v, overflow) := pack64 (BitVec.ofNat 64 bits) e
        (v.toNat, if overflow then .range else .ok)

/-- Go 1.27.0 internal/strconv/uscale.go:138–158. -/
def parseFloat32 (d : BitVec 64) (p : Int) (negative : Bool) := scaled d p negative true

/-- Go 1.27.0 internal/strconv/uscale.go:112–133. -/
def parseFloat64 (d : BitVec 64) (p : Int) (negative : Bool) := scaled d p negative false

private def raiseTo (limit : Nat) : Nat → Nat → Int → Nat × Int
  | 0, m, e => (m,e)
  | fuel+1, m, e => if m != 0 && m < limit then raiseTo limit fuel (m*2) (e-1) else (m,e)

private def lowerTo (limit : Nat) (minExp : Int) : Nat → Nat → Int → Nat × Int
  | 0, m, e => (m,e)
  | fuel+1, m, e =>
    if m ≥ limit || (m > 1 && e < minExp) then lowerTo limit minExp fuel (m/2 ||| m%2) (e+1)
    else (m,e)

/-- Go 1.27.0 internal/strconv/atof.go:510–573. Returns native-width bits
before the source's lossless widening of the binary32 carrier. -/
def atofHex (m : Nat) (p : Int) (negative trunc narrow : Bool) : Nat × Error :=
  let width := fractionBits narrow
  let minimum : Int := if narrow then -126 else -1022
  let maximum : Int := if narrow then 127 else 1023
  let (m,e) := raiseTo (2^(width+2)) 64 m (p + Int.ofNat width)
  let (m,e) := lowerTo (2^(width+3)) (minimum-2) 128 (if trunc then m ||| 1 else m) e
  let mant := m/4 + if (m%4 ||| (m/4)%2) == 3 then 1 else 0
  let carry := mant == 2^(width+1)
  let mant := if carry then mant/2 else mant
  let e := e + (if carry then 3 else 2)
  if mant ≥ 2^width && e > maximum then result narrow negative (infinity narrow)
  else
    let exponentPart := if mant < 2^width then 0 else (e-minimum+1).toNat
    result narrow negative (exponentPart * 2^width + mant % 2^width)

private def widen (bits : Nat) : Nat :=
  let m := bits % 2^23
  let exp := bits / 2^23 % 256
  let negative := bits ≥ 2^31
  if exp == 255 then signBit false negative + infinity false + m*2^29
  else if exp == 0 && m == 0 then signBit false negative
  else if exp > 0 then signBit false negative + (exp + 896)*2^52 + m*2^29
  else
    let top := m.log2
    signBit false negative + (874+top)*2^52 + (m-2^top)*2^(52-top)

structure Parsed where
  bits : Nat
  consumed : Nat
  error : Error
  deriving DecidableEq

private def parse (input : List Nat) (narrow : Bool) : Parsed :=
  let (word, used, found) := special input
  if found then
    let bits := word.word.toNat
    ⟨if !narrow then bits else if bits == 0x7ff8000000000001 then 0x7fc00000
      else signBit true (bits ≥ 2^63) + infinity true, used, .ok⟩
  else
    let scanned := readFloat input
    let (bits, error) :=
      if !scanned.ok then (0,.syntax)
      else if scanned.hex then atofHex scanned.mantissa scanned.exponent scanned.negative scanned.truncated narrow
      else if !scanned.truncated then decimalValue narrow scanned.negative scanned.mantissa scanned.exponent
      else
        let zero : DecimalText.Decimal := ⟨[],0,0,false,false⟩
        let (number, ok) := DecimalScale.set zero (input.take scanned.consumed)
        if ok then decimalFloatBits number narrow else (0,.syntax)
    ⟨bits, scanned.consumed, error⟩

-- Go 1.27.0 internal/strconv/atof.go:574–689. Decimal fast paths and
-- fallback agree at the tested bit-pattern boundary with exact rounding.
def atof32 (input : List Nat) := parse input true
def atof64 (input : List Nat) := parse input false

/-- Go 1.27.0 internal/strconv/atof.go:726–732. -/
def parseFloatPrefix (input : List Nat) (width : Int) : Parsed :=
  if width == 32 then let r := atof32 input; { r with bits := widen r.bits }
  else atof64 input

/-- Go 1.27.0 internal/strconv/atof.go:718–724. -/
def parseFloat (input : List Nat) (width : Int) : Nat × Error :=
  let r := parseFloatPrefix input width
  if r.consumed != input.length then (0,.syntax) else (r.bits, r.error)

/-- Go 1.27.0 strconv/number.go:93–100. The diagnostic preserves the entire
source string; syntax and range categories correspond to the public sentinels. -/
def publicParseFloat (input : List Nat) (width : Int) : Nat × Option (List Nat × Error) :=
  let (word, error) := parseFloat input width
  (word, if error == .ok then none else some (input, error))

theorem readFloat_empty : readFloat [] = {} := rfl

theorem decimalFloatBits_zero (digits : List Nat) (point : Int) (flag narrow : Bool) :
    decimalFloatBits ⟨digits,0,point,false,flag⟩ narrow = (0,.ok) := by
  cases narrow <;> rfl

theorem atof32exact_wide (e : Int) (neg : Bool) :
    atof32exact (2^23) e neg = (0,false) := rfl

theorem atof64exact_wide (e : Int) (neg : Bool) :
    atof64exact (2^52) e neg = (0,false) := rfl

theorem atofHex_zero (exponent : Int) :
    atofHex 0 exponent false false false = (0,.ok) := by
  simp [atofHex, raiseTo, lowerTo, fractionBits, result, signBit, infinity]

theorem parseFloat32_underflow (d : BitVec 64) (p : Int) (negative : Bool)
    (c : GoLean.Strconv.ScaleHelpers.Scaler)
    (h : (scaleInputs d p true).2.2 = some c)
    (shift : 64 ≤ c.shift) :
    parseFloat32 d p negative = (signBit true negative,.ok) := by
  simp [parseFloat32, scaled, h, shift]

theorem parseFloat64_underflow (d : BitVec 64) (p : Int) (negative : Bool)
    (c : GoLean.Strconv.ScaleHelpers.Scaler)
    (h : (scaleInputs d p false).2.2 = some c)
    (shift : 64 ≤ c.shift) :
    parseFloat64 d p negative = (signBit false negative,.ok) := by
  simp [parseFloat64, scaled, h, shift]

theorem atof32_empty : atof32 [] = ⟨0,0,.syntax⟩ := rfl
theorem atof64_empty : atof64 [] = ⟨0,0,.syntax⟩ := rfl
theorem parseFloatPrefix_empty : parseFloatPrefix [] 32 = ⟨0,0,.syntax⟩ := rfl
theorem parseFloat_empty : parseFloat [] 64 = (0,.syntax) := rfl
theorem publicParseFloat_empty : publicParseFloat [] 64 = (0,some ([],.syntax)) := rfl

end GoLean.Internal.Strconv.FloatRead
