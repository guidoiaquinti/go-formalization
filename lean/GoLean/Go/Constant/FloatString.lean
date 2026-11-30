import GoLean.Go.Constant.Make
import GoLean.Math.Big.FloatIEEE
import GoLean.Math.Big.FloatDecimalFormat
import GoLean.Math.Big.RoundShortest
import GoLean.Math.Pow

namespace GoLean.Go.Constant

open GoLean.Math
open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatIEEE (float64)
open GoLean.Math.Big.DecimalRound (Decimal round)
open GoLean.Math.Big.RoundShortest (decimalOfDyadic roundShortestBetween)
open GoLean.Math.Big.FloatDecimalFormat (fmtE fmtF)

private def signBit : Nat := 0x8000000000000000
private def infinityBits : Nat := 0x7ff0000000000000

private def packInt (value : Int) : Nat :=
  roundSigned (value * (2 ^ 1074 : Nat)) 1

private def unpackDyadic (positiveWord : Nat) : Nat × Int :=
  let exponent : Nat := positiveWord / 2 ^ 52
  let fraction := positiveWord % 2 ^ 52
  if exponent == 0 then (fraction, -1074)
  else (2 ^ 52 + fraction, (exponent : Int) - 1075)

private def shortest (word mantissa : Nat) (scale : Int) (decimal : Decimal) : Decimal :=
  let narrowerLower := 2 ^ 53 ≤ word && mantissa == 2 ^ 52
  let lower := if narrowerLower then decimalOfDyadic (4 * mantissa - 1) (scale - 2)
    else decimalOfDyadic (2 * mantissa - 1) (scale - 1)
  let upper := decimalOfDyadic (2 * mantissa + 1) (scale - 1)
  roundShortestBetween decimal lower upper (mantissa % 2 == 0)

private def renderBinary64 (word : Nat) (useShortest : Bool) : String :=
  let absWord := word % signBit
  let sign := if word ≥ signBit then "-" else ""
  if absWord == 0 then sign ++ "0" else
    let (mantissa, scale) := unpackDyadic absWord
    let decimal := decimalOfDyadic mantissa scale
    let decimal := if useShortest then shortest absWord mantissa scale decimal else round decimal 6
    let e := decimal.exponent - 1
    let bytes := if e < -4 || 6 ≤ e then
      fmtE [] 101 (Int.ofNat decimal.used - 1) decimal
      else fmtF [] (max 0 (Int.ofNat decimal.used - decimal.exponent)) decimal
    sign ++ String.ofList (bytes.map Char.ofNat)

private def isInteger (sig : Nat) (scale : Int) : Bool :=
  sig % 2 ^ (-scale).toNat == 0

private def decimalMantissa (arm64 fused : Bool) (x : State) (sig : Nat) (scale : Int) : Nat × Int :=
  let bits := sig.log2 + 1
  let exp := scale + Int.ofNat bits
  let mant := (float64 { x with magnitude := .finite sig (-Int.ofNat bits) }).1
  let d := multiplyWords (packInt exp) 0x3fd34413509f79ff
  let e := Int.tdiv (signedUnits d) (2 ^ 1074)
  let correction := subtractWords d (packInt e)
  let power := (powWords arm64 fused 0x4024000000000000 (BitVec.ofNat 64 correction)).getD 0
  let adjusted := multiplyWords mant power
  let magnitude := adjusted % signBit
  if magnitude < 0x3feffffef39085f5 then (multiplyWords adjusted 0x4024000000000000, e - 1)
  else if magnitude ≥ 0x4024000000000000 then (divideWords adjusted 0x4024000000000000, e + 1)
  else (adjusted, e)

/-- Go 1.27.0 src/go/constant/value.go:190–235. The profile chooses the
    existing pinned Go math.Pow implementation used in the scaled branch. -/
def floatString (arm64 fused : Bool) (x : State) : String :=
  match x.magnitude with
  | .zero => if x.negative then "-0" else "0"
  | .infinity => if x.negative then "-Inf" else "+Inf"
  | .finite sig scale =>
    let word := (float64 x).1
    let magnitude := word % signBit
    if magnitude != 0 && magnitude != infinityBits then
      let initial := renderBinary64 word false
      if !isInteger sig scale && !(initial.contains '.') then renderBinary64 word true else initial
    else
      let (mantissa, exponent) := decimalMantissa arm64 fused x sig scale
      let sign := if exponent < 0 then "" else "+"
      s!"{renderBinary64 mantissa false}e{sign}{exponent}"

/-- Go 1.27.0 src/go/constant/value.go:187 rounds via rtof before String. -/
def ratString (arm64 fused : Bool) (value : FractionTerms) : String :=
  let rounded := roundedRat512 value
  let magnitude := if rounded.n == 0 then .zero
    else .finite rounded.n.natAbs (-Int.ofNat rounded.d.log2)
  floatString arm64 fused ⟨magnitude, rounded.n < 0, 512, 0, 0⟩

theorem floatString_infinity (arm64 fused negative : Bool) (p m : Nat) (a : Int) :
    floatString arm64 fused ⟨.infinity, negative, p, m, a⟩ =
      if negative then "-Inf" else "+Inf" := rfl

theorem ratString_zero (arm64 fused : Bool) (denominator : Nat) :
    ratString arm64 fused ⟨0, denominator⟩ = "0" := rfl

end GoLean.Go.Constant
