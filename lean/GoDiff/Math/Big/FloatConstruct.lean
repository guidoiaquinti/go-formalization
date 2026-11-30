import GoLean.Math.Big.FloatConstruct
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.FloatState (State)
open GoLean.Math.Big.FloatConstruct

private def render (x : State) : String :=
  let magnitude :=
    match x.magnitude with
    | .zero => "0"
    | .infinity => "inf"
    | .finite sig e =>
      let n := sig * 2 ^ e.toNat
      let d := 2 ^ (-e).toNat
      let g := n.gcd d
      s!"{n/g}/{d/g}"
  s!"{magnitude}:{x.negative}:{x.precision}:{x.mode}:{x.accuracy}"

def main : IO Unit := runTuple fun row => do
  let kind :: sign :: p :: mode :: accuracy :: value :: word :: binary :: newPrec :: raw := row |
    throw (IO.userError "expected Float construction parameters")
  let magnitude := match kind with
    | 0 => .zero
    | 1 => .finite 13 (-3)
    | _ => .infinity
  let z : State := ⟨magnitude, sign != 0, p.toNat, mode.toNat, accuracy⟩
  let word ← wordInput 64 word
  let binary ← wordInput 64 binary
  let (reason, result) := setFloat64 z binary
  let setting := (reason.map (fun reason => "panic:" ++ reason ++ ":")).getD "" ++ render result
  let fresh := match newFloat binary with
    | .error reason => "panic:" ++ reason
    | .ok result => render result
  return String.intercalate "|" [
    render (setBits64 z (sign != 0) word), render (setUint64 z word), render (setInt64 z word),
    render (setInt z value), render (setPrec z newPrec.toNat), setting, fresh,
    String.intercalate "," ((nanError (raw.map Int.toNat)).map toString)]
