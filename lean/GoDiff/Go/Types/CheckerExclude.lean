import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.CheckerExclude

open GoLean.Go.Types.CheckerExclude

private def mode (code : Int) : Mode :=
  match code with
  | 0 => .invalid
  | 1 => .noValue
  | 2 => .builtin
  | 3 => .typeExpression
  | _ => .ordinary code.toNat

private def code : Mode → Nat
  | .invalid => 0
  | .noValue => 1
  | .builtin => 2
  | .typeExpression => 3
  | .ordinary tag => tag

private def category : Reason → String
  | .requiresValue => "value"
  | .requiresValueOrType => "value-or-type"
  | .uncalledBuiltin => "builtin"
  | .notExpression => "type"

def main : IO Unit := runTuple fun row => do
  let [n, b, t, input, pos] := row | throw (IO.userError "incomplete exclusion profile")
  let (x, report) := checkerExclude ⟨n == 1, b == 1, t == 1⟩ ⟨mode input, pos.toNat, ()⟩
  let suffix := report.map (fun d => s!":{category d.reason}@{d.position}")
  return toString (code x.mode) ++ suffix.getD ""
