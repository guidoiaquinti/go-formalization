import GoLean.Math.Big.FloatParse
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatParse

private def value (s : State) : String :=
  let neg := if s.negative then "-" else ""
  let binary := match s.magnitude with
    | .infinity => if s.negative then "-Inf" else "+Inf"
    | .zero => neg ++ "0"
    | .finite m exp =>
      let shift := s.precision - (m.log2+1)
      let shr := m.log2+1 - s.precision
      let significand := m * 2^shift / 2^shr
      let exponent := exp - Int.ofNat shift + Int.ofNat shr
      s!"{neg}{significand}p{if exponent < 0 then "" else "+"}{exponent}"
  s!"{binary}:{s.precision}:{s.mode}:{s.accuracy}"

private def opt (s : Option State) : String := s.map value |>.getD "-"

private def observation (s : Outcome) : String :=
  let err := String.intercalate "," (s.error.toUTF8.data.toList.map (toString ∘ UInt8.toNat))
  s!"{s.base}:{err}:{opt s.value}"

def main : IO Unit := runTuple fun row => do
  let base :: prec :: mode :: raw := row | throw (IO.userError "expected float parse fixture")
  let bytes := raw.map Int.toNat
  let b := base.toNat
  let p := prec.toNat
  let m := mode.toNat
  return observation (parse bytes b p m) ++ "|" ++
    observation (parseFloat bytes b p m) ++ "|" ++
    (if b == 0 then opt (setString bytes p m) else "-")
