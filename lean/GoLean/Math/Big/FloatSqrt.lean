import GoLean.Math.Big.FloatArith
import GoLean.Math.Big.FloatIEEE
import GoLean.Math.Big.FloatQuotient
import GoLean.Math.Sqrt

namespace GoLean.Math.Big.FloatSqrt

open FloatState (State Magnitude)

private def empty (precision mode : Nat) : State := ⟨.zero, false, precision, mode, 0⟩

private def scale (value : State) (power : Int) : State :=
  match value.magnitude with
  | .finite sig exp => { value with magnitude := .finite sig (exp + power) }
  | _ => value

private def reciprocalSeed (x : State) : Option State := do
  let input := BitVec.ofNat 64 (FloatIEEE.float64 x).1
  let sqrtWord ← GoLean.Math.sqrtWord input
  let binaryRoot := (FloatConstruct.setFloat64 (empty 53 0) (BitVec.ofNat 64 sqrtWord)).2
  return (FloatQuotient.quo (empty 53 0) ⟨.finite 1 0, false, 53, 0, 0⟩ binaryRoot).2

private def refine (x : State) (target : Nat) : Nat → State → State
  | 0, guess => guess
  | fuel + 1, guess =>
    if guess.precision ≥ target then guess
    else
      let guess := { guess with precision := 2 * guess.precision }
      let work := empty guess.precision 0
      let square := (FloatArith.mul work guess guess).state
      let product := (FloatArith.mul work x square).state
      let difference := (FloatArith.sub work ⟨.finite 3 0, false, 53, 0, 0⟩ product).state
      let next := scale (FloatArith.mul work guess difference).state (-1)
      refine x target fuel next

def sqrtInverse (z x : State) : Option State := do
  let seed ← reciprocalSeed x
  let target := z.precision + 32
  let inverse := refine x target (target.log2 + 2) seed
  return (FloatArith.mul z x inverse).state

structure Result where
  state : State
  failure : Option String := none

def sqrt (z x : State) : Result :=
  let precision := if z.precision == 0 then x.precision else z.precision
  let z := { z with precision }
  match x.magnitude with
  | .zero => ⟨{ z with magnitude := .zero, negative := x.negative, accuracy := 0 }, none⟩
  | .infinity =>
    if x.negative then ⟨z, some "square root of negative operand"⟩
    else ⟨{ z with magnitude := .infinity, negative := false, accuracy := 0 }, none⟩
  | .finite sig exp =>
    if x.negative then ⟨z, some "square root of negative operand"⟩
    else
      let width := Int.ofNat (sig.log2 + 1)
      let b := exp + width
      let normalized := { x with magnitude := .finite sig (b.tmod 2 - width), precision }
      match sqrtInverse normalized normalized with
      | none => ⟨z, some "unexpected finite seed failure"⟩
      | some root => ⟨{ scale root (b.tdiv 2) with accuracy := 0 }, none⟩

theorem sqrt_negativeZero (z : State) :
    (sqrt z ⟨.zero, true, 53, 2, 0⟩).state.negative = true := rfl

theorem sqrt_negativeInfinity (z : State) :
    (sqrt z ⟨.infinity, true, 53, 2, 0⟩).failure =
      some "square root of negative operand" := rfl

theorem sqrtInverse_present {z x : State} {seed : State} (h : reciprocalSeed x = some seed) :
    (sqrtInverse z x).isSome = true := by simp [sqrtInverse, h]

end GoLean.Math.Big.FloatSqrt
