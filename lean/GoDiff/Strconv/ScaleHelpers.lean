import GoLean.Strconv.ScaleHelpers
import GoDiff.Math.Bits.Tuple

open GoLean.Strconv.ScaleHelpers

private def wire (x : Option Word) : String :=
  (x.map fun v => toString v.toNat).getD "panic"

def main : IO Unit := runTuple fun row => do
  let [u, divisor, shift, delta, m32, e32, m64, e64, skew, e, p, lp, hi, lo, scShift] := row
    | throw (IO.userError "expected scaling primitive fixture")
  let u ← wordInput 64 u
  let d ← wordInput 64 divisor
  let m32 ← wordInput 32 m32
  let m64 ← wordInput 64 m64
  let hi ← wordInput 64 hi
  let lo ← wordInput 64 lo
  let (packed32, range32) := pack32 m32 e32
  let (packed64, range64) := pack64 m64 e64
  let pre := match prescale e p lp with
    | none => "panic"
    | some c => s!"{c.high.toNat},{c.low.toNat},{c.shift}"
  return String.intercalate "|" [
    toString (floor u).toNat, toString (roundHalfDown u).toNat, toString (round u).toNat,
    toString (roundHalfUp u).toNat, toString (ceil u).toNat, toString (nudge u delta).toNat,
    toString (unmin u).toNat, wire (div u d), wire (rsh u shift), toString (skewed skew),
    s!"{packed32.toNat},{range32}", s!"{packed64.toNat},{range64}", pre,
    toString (uscale u ⟨hi, lo, scShift⟩).toNat]
