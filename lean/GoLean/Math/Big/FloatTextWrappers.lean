import GoLean.Math.Big.RoundShortest
import GoLean.Math.Big.FloatDecimalFormat
import GoLean.Math.Big.FloatState

namespace GoLean.Math.Big.FloatTextWrappers

open FloatState (State)
open DecimalRound (Decimal round)
open RoundShortest (decimalOfDyadic roundShortest)
open FloatDecimalFormat (fmtE fmtF)

private def bytes (s : String) : List Nat :=
  s.toUTF8.data.toList.map UInt8.toNat

private def formatDecimal (d : Decimal) (shortest : Bool) : List Nat :=
  let precision : Int := if shortest then Int.ofNat d.used else 10
  let cutoff := if shortest then 6
    else if precision > Int.ofNat d.used && Int.ofNat d.used >= d.exponent
         then Int.ofNat d.used else precision
  let exponent := d.exponent-1
  if exponent < -4 || exponent >= cutoff then
    fmtE [] 101 (min precision (Int.ofNat d.used)-1) d
  else
    let p := if precision > d.exponent then Int.ofNat d.used else precision
    fmtF [] (max 0 (p-d.exponent)) d

/-- The g branches of Go 1.27.0 math/big/ftoa.go:67–164, specialized
    to the two precisions used by the public text wrappers. -/
def general (x : State) (shortest : Bool) : List Nat :=
  match x.magnitude with
  | .infinity => bytes (if x.negative then "-Inf" else "+Inf")
  | .zero => bytes (if x.negative then "-0" else "0")
  | .finite significand scale =>
    let decimal := decimalOfDyadic significand scale
    let exponent := scale + Int.ofNat (significand.log2+1)
    let d := if shortest then roundShortest decimal significand x.precision exponent
      else round decimal 10
    (if x.negative then [45] else []) ++ formatDecimal d shortest

/-- Go 1.27.0 math/big/floatmarsh.go:112–117. -/
def appendText (initial : List Nat) (x : Option State) : List Nat :=
  initial ++ match x with | none => bytes "<nil>" | some value => general value true

/-- Go 1.27.0 math/big/floatmarsh.go:122–124. -/
def marshalText (x : Option State) : List Nat := appendText [] x

/-- Go 1.27.0 math/big/ftoa.go:61–63. A nil receiver panics in Text. -/
def floatString (x : Option State) : Option (List Nat) :=
  x.map (fun value => general value false)

theorem appendText_nil (initial : List Nat) :
    appendText initial none = initial ++ [60,110,105,108,62] := rfl
theorem marshalText_uses_append (x : Option State) : marshalText x = appendText [] x := rfl
theorem floatString_nil : floatString none = none := rfl
theorem floatString_negative_zero :
    floatString (some ⟨.zero,true,7,0,0⟩) = some [45,48] := rfl

end GoLean.Math.Big.FloatTextWrappers
