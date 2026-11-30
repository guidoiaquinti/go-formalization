import GoLean.Time.TZRules
import GoDiff.Math.Bits.Tuple

open GoLean.Time

private def bytes (s : List Nat) := String.intercalate "," (s.map toString)

private def kindNumber : TZKind → Nat
  | .julian => 0
  | .ordinal => 1
  | .monthWeekday => 2

def main : IO Unit := runTuple fun row => do
  let w :: year :: kind :: d :: week :: month :: sec :: off :: last :: unix :: ruleLen :: raw := row |
    throw (IO.userError "expected transition input")
  let w := w.toNat
  let raw := raw.map Int.toNat
  let ruleInput := raw.take ruleLen.toNat
  let spec := raw.drop ruleLen.toNat
  let r : TZRule := ⟨if kind == 0 then .julian else if kind == 1 then .ordinal else .monthWeekday,
    d,week.toNat,month.toNat,sec⟩
  let rule := match tzsetRule w ruleInput with
    | none => "bad"
    | some (r,rest) => s!"{kindNumber r.kind},{r.day},{r.week},{r.month},{r.atSecond}:{bytes rest}"
  let selected := match tzset w spec last unix with
    | none => "bad"
    | some z => s!"{bytes z.name}:{z.offset},{z.first},{z.stop},{z.daylight}"
  return s!"{rule}|{tzruleTime w year r off}|{selected}"
