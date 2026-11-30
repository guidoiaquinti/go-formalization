import GoLean.Math.Big.FloatParse
import GoLean.Math.Big.IntParse

namespace GoLean.Math.Big.RatParse

structure Fraction where
  numerator : Int
  denominator : Nat
deriving Repr, DecidableEq

private def reduce (numerator : Int) (denominator : Nat) : Fraction :=
  let gcd := numerator.natAbs.gcd denominator
  ⟨numerator / Int.ofNat gcd, denominator / gcd⟩

private def signed64 (x : Int) : Int :=
  (BitVec.ofInt 64 x).toInt

private def scale (part : FloatParse.FiniteComponents) : Option Fraction :=
  if part.exponent < -9223372036854775808 || part.exponent > 9223372036854775807 then none
  else if part.magnitude == 0 then some ⟨0, 1⟩
  else
    let frac := Int.ofNat part.fractional
    let factor := match part.base with | 8 => 3 | 16 => 4 | _ => 1
    let exp2 := signed64 (part.exponent - frac * factor)
    let exp5 := signed64 ((if part.exponentBase == 10 then part.exponent else 0) -
      if part.base == 10 then frac else 0)
    if exp5.natAbs > 1000000 || exp2.natAbs > 10000000 then none
    else
      let a := part.magnitude * 2 ^ exp2.toNat * 5 ^ exp5.toNat
      let b := 2 ^ (-exp2).toNat * 5 ^ (-exp5).toNat
      let a := Int.ofNat a
      some (reduce (if part.negative then -a else a) b)

-- Failure leaves the Go receiver unspecified. The model records acceptance and
-- the normalized numerator and denominator for every successful parse.
def setString (bytes : List Nat) : Option Fraction :=
  match bytes.span (· != 47) with
  | (numerator, _ :: denominator) => do
    let n ← IntParse.setString 0 numerator
    let d := IntParse.natScan 0 denominator
    if d.error != "" || !d.remaining.isEmpty || d.value == 0 then none
    else some (reduce n d.value)
  | _ => (FloatParse.scannedFiniteComponents bytes).bind scale

def setStringReceiver (receiver : Bool) (bytes : List Nat) : Except Unit (Option Fraction) :=
  if receiver then .ok (setString bytes)
  else if bytes.isEmpty then .ok none else .error ()

theorem setStringReceiver_nil (first : Nat) (rest : List Nat) :
    setStringReceiver false (first :: rest) = .error () := rfl

theorem setString_mixedRatio :
    setStringReceiver true [45,48,120,65,47,48,98,49,48] = .ok (some ⟨-5,1⟩) := rfl

theorem setString_rejectsScale :
    setStringReceiver true [49,101,49,48,48,48,48,48,49] = .ok none := rfl

end GoLean.Math.Big.RatParse
