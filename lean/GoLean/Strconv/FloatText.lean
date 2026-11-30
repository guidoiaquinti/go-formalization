import GoLean.Strconv.IntegerFormat
import GoLean.Strconv.QuoteRune

namespace GoLean.Strconv.FloatText

abbrev Bytes := List Nat

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat
private def withSign (negative : Bool) : Bytes := if negative then [45] else []
private def zeros (n : Nat) : Bytes := List.replicate n 48

private def signedExponent (value : Int) (minimum : Nat) : Bytes :=
  let digits := ascii (toString value.natAbs)
  withSign (value < 0) ++ (if value ≥ 0 then [43] else []) ++ zeros (minimum - digits.length) ++ digits

private def expText (digits : Bytes) (dp precision : Int) (format : Nat) : Bytes :=
  let first := digits.head?.getD 48
  let after := digits.drop 1
  let n := precision.toNat
  let frac := if n == 0 then [] else [46] ++ after.take n ++ zeros (n - after.length)
  let exponent := if digits.isEmpty then 0 else dp - 1
  [first] ++ frac ++ [format] ++ signedExponent exponent 2

private def fixedText (digits : Bytes) (dp precision : Int) : Bytes :=
  let point := dp.toNat
  let integer := if point == 0 then [48] else digits.take point ++ zeros (point - digits.length)
  let n := precision.toNat
  let leading := min n (-dp).toNat
  let after := digits.drop (dp + Int.ofNat leading).toNat
  let fraction := zeros leading ++ after.take (n - leading) ++ zeros (n - leading - after.length)
  integer ++ (if n == 0 then [] else [46] ++ fraction)

/-- Go 1.27.0 internal/strconv/ftoa.go:347–470.
The exponent is bounded to the decimal widths used for binary floats. -/
def fmtEFG (dst : Bytes) (negative : Bool) (digits : Bytes) (dp precision : Int)
    (format : Nat) (shortest : Bool) : Bytes :=
  let nd := Int.ofNat digits.length
  let (f, p) :=
    if format == 103 || format == 71 then
      let threshold := if shortest then 6 else if precision > nd && nd ≥ dp then nd else precision
      if dp - 1 < -4 || dp - 1 ≥ threshold then
        (if format == 103 then 101 else 69, min precision nd - 1)
      else
        (102, max 0 ((if precision > dp then nd else precision) - dp))
    else (format, precision)
  if f == 101 || f == 69 then dst ++ withSign negative ++ expText digits dp p f
  else if f == 102 then dst ++ withSign negative ++ fixedText digits dp p
  else dst ++ [37, f]

/-- Go 1.27.0 internal/strconv/ftoa.go:473–484. -/
def fmtB (dst : Bytes) (negative : Bool) (mantissa : BitVec 64) (exponent : Int) : Bytes :=
  dst ++ withSign negative ++ (GoLean.Strconv.integerFormatUint mantissa 10).getD [] ++
    [112] ++ signedExponent exponent 0

private def normalize : Nat → BitVec 64 → Int → BitVec 64 × Int
  | 0, m, e => (m, e)
  | fuel + 1, m, e =>
    if m == 0 || m.getLsbD 60 then (m, e)
    else normalize fuel (m <<< 1) (e - 1)

private def roundMantissa (mantissa : BitVec 64) (exponent precision : Int) : BitVec 64 × Int :=
  if 0 ≤ precision && precision < 15 then
    let shift := 4 * precision.toNat
    let extra := (mantissa <<< shift) &&& (2^60 - 1)
    let top := mantissa >>> (60 - shift)
    let rounded := if (extra ||| (top &&& 1)) > 2^59 then top + 1 else top
    let widened := rounded <<< (60 - shift)
    if widened.getLsbD 61 then (widened >>> 1, exponent + 1) else (widened, exponent)
  else (mantissa, exponent)

private def hexChars (mantissa : BitVec 64) (upper : Bool) (length : Nat) : Bytes :=
  (List.range length).map fun i =>
    let nibble := ((mantissa <<< (i * 4)) >>> 60).toNat
    if nibble < 10 then nibble + 48 else nibble + if upper then 55 else 87

/-- Go 1.27.0 internal/strconv/ftoa.go:487–571.
The mantissa is bounded to the bits used by binary32 and binary64. -/
def fmtX (dst : Bytes) (precision : Int) (format : Nat) (negative : Bool)
    (mantissa : BitVec 64) (exponent : Int) (mantBits : Nat) : Bytes :=
  let (mantissa, exponent) := normalize 64 (mantissa <<< (60 - mantBits))
    (if mantissa == 0 then 0 else exponent)
  let (kept, exponent) := roundMantissa mantissa exponent precision
  let upper := format == 88
  let fractional := kept <<< 4
  let fraction :=
    if precision < 0 then ((hexChars fractional upper 15).reverse.dropWhile (· == 48)).reverse
    else hexChars fractional upper precision.toNat
  dst ++ withSign negative ++ [48, format, if kept.getLsbD 60 then 49 else 48] ++
    (if fraction.isEmpty then [] else 46 :: fraction) ++
    [if format == (format ||| 32) then 112 else 80] ++ signedExponent exponent 2

theorem fmtEFG_unknown (dst digits : Bytes) (negative shortest : Bool) (dp precision : Int) :
    fmtEFG dst negative digits dp precision 63 shortest = dst ++ [37,63] := rfl

theorem fmtB_zero : fmtB [] false 0 0 = ascii "0p+0" := rfl

theorem fmtX_prefix (dst : Bytes) (precision : Int) (format : Nat) (negative : Bool)
    (mantissa : BitVec 64) (exponent : Int) (mantBits : Nat) :
    (fmtX dst precision format negative mantissa exponent mantBits).take dst.length = dst := by
  simp only [fmtX, List.append_assoc, List.take_left]

end GoLean.Strconv.FloatText
