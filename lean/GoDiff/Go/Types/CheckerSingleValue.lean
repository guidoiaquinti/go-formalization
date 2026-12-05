import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerSingleValue

open GoLean.Go.Types.CheckerSingleValue

private def mode (code : Int) : Mode :=
  match code with
  | 0 => .invalid
  | 7 => .computed
  | _ => .ordinary code.toNat

private def modeCode : Mode → Nat
  | .invalid => 0
  | .computed => 7
  | .ordinary tag => tag

def main : IO Unit := runTuple fun row => do
  let [input, arity, position] := row | throw (IO.userError "incomplete single-value profile")
  let shape := if arity < 2 then Shape.scalar else .multiple (arity.toNat - 2)
  let (out, report) := checkerSingleValue ⟨mode input, shape, position.toNat, ()⟩
  let suffix := report.map (fun d => s!":multiple@{d.position}")
  return toString (modeCode out.mode) ++ suffix.getD ""
