import GoLean.Math.Big.LegacyRand
import GoLean.Math.Big.WordExponent

namespace GoLean.Math.Big.MillerRabin

open LegacyRand (State nextUint32)
open WordExponent (powMod)

inductive Result where
  | probable
  | composite
  | underflow
  | emptyLimit
  | sampleLimit
deriving Repr, DecidableEq

private def splitTwos : Nat → Nat → Nat → Nat × Nat
  | 0, n, count => (n, count)
  | fuel + 1, n, count => if n % 2 == 0 then splitTwos fuel (n / 2) (count + 1)
    else (n, count)

private def seedWord (wordBits n : Nat) : Int :=
  let word := n % 2 ^ wordBits
  let value := Int.ofNat word
  if wordBits == 64 && word >= 2 ^ 63 then value - Int.ofNat (2 ^ 64) else value

private def drawWords : Nat → Nat → Nat → State → Nat × State
  | 0, value, _, state => (value, state)
  | left + 1, value, scale, state =>
    let (word, next) := nextUint32 state
    drawWords left (value + word * scale) (scale * 2 ^ 32) next

private def sample (limit bits draws : Nat) : Nat → State → Option (Nat × State)
  | 0, _ => none
  | fuel + 1, state =>
    let (raw, next) := drawWords draws 0 1 state
    let masked := raw % 2 ^ bits
    if masked < limit then some (masked + 2, next)
    else sample limit bits draws fuel next

private def checkSquares (n : Nat) : Nat → Nat → Bool
  | 0, _ => false
  | remaining + 1, value =>
    let next := value * value % n
    if next == n - 1 then true
    else if next == 1 then false
    else checkSquares n remaining next

def witnessPasses (n exponent twos base : Nat) : Bool :=
  let value := powMod base exponent n
  value == 1 || value == n - 1 || checkSquares n (twos - 1) value

private def rounds (wordBits n exponent twos : Nat) (forceTwo : Bool) :
    Nat → State → Result
  | 0, _ => .probable
  | left + 1, state =>
    if left == 0 && forceTwo then
      if witnessPasses n exponent twos 2 then .probable else .composite
    else if n == 3 then .emptyLimit
    else
      let limit := n - 3
      let bits := limit.log2 + 1
      let draws := ((bits + wordBits - 1) / wordBits) * (wordBits / 32)
      match sample limit bits draws 512 state with
      | none => .sampleLimit
      | some (base, next) =>
        if witnessPasses n exponent twos base then rounds wordBits n exponent twos forceTwo left next
        else .composite

def probablyPrimeMillerRabin (wordBits n : Nat) (repetitions : Int) (forceTwo : Bool) : Result :=
  if n < 3 then .underflow
  else
    let (exponent, twos) := splitTwos n.log2 (n - 1) 0
    rounds wordBits n exponent twos forceTwo repetitions.toNat (LegacyRand.seed (seedWord wordBits n))

theorem strongBaseTwo_341 : witnessPasses 341 85 2 2 = false := by decide

theorem strongBaseTwo_2047 : witnessPasses 2047 1023 1 2 = true := by decide

theorem belowThree (wordBits : Nat) (repetitions : Int) (forceTwo : Bool) :
    probablyPrimeMillerRabin wordBits 2 repetitions forceTwo = .underflow := rfl

end GoLean.Math.Big.MillerRabin
