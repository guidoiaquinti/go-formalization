import GoLean.Math.Big.FloatParse
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatParse

def main : IO Unit := runTuple fun row => do
  let base :: precision :: mode :: bytes := row
    | throw (IO.userError "expected base, precision, mode and bytes")
  let r := scan (bytes.map Int.toNat) base.toNat precision.toNat mode.toNat
  let remaining := String.intercalate "," (r.remaining.map toString)
  let value := match r.result.value with
    | none => "-"
    | some value =>
      let magnitude := match value.magnitude with
        | .zero => "0"
        | .infinity => "inf"
        | .finite n e =>
          let a := n * 2^e.toNat
          let b := 2^(-e).toNat
          let g := Nat.gcd a b
          s!"{a/g}/{b/g}"
      s!"{magnitude}:{value.negative}:{value.precision}:{value.mode}:{value.accuracy}"
  return s!"{r.result.base}|{r.result.error}|{remaining}|{value}"
