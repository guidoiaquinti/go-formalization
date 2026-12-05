import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.OperandSetConst

open GoLean.Go.Constant
open GoLean.Go.Types.OperandSetConst

private def text (value : Option LiteralValue) : IO String :=
  match value with
  | none => pure "nil"
  | some (.integer (.small n)) => pure s!"int:{n.toInt}"
  | some (.integer (.large n)) => pure s!"int:{n}"
  | some (.floating (.rational f)) => pure s!"float:{f.n}/{f.d}"
  | some (.imaginary (.rational f)) => pure s!"imag:{f.n}/{f.d}"
  | some (.string bytes) => pure ("string:" ++ String.intercalate "," (bytes.map toString))
  | _ => throw (IO.userError "literal outside canonical fixture")

def main : IO Unit := runTuple fun row => do
  let mode :: kind :: stale :: token :: bytes := row
    | throw (IO.userError "expected operand state, token, and literal")
  let before := if stale = 0 then none
    else if stale = 1 then some (LiteralValue.integer (.small 12345))
    else some (LiteralValue.string [111,108,100])
  match setConst ⟨mode.toNat, kind.toNat, before⟩ token.toNat (bytes.map Int.toNat) with
  | .error () => return "panic"
  | .ok result => return s!"{result.mode} {result.kind} {← text result.val}"
