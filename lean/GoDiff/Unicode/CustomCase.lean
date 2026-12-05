import GoDiff.Math.Bits.Tuple
import GoLean.Unicode.CustomCase

open GoLean.Unicode.CaseConversion

private def decode : List Int → IO (List CaseRange)
  | [] => pure []
  | lo :: hi :: upper :: lower :: title :: rest => do
    return ⟨lo, hi, upper, lower, title⟩ :: (← decode rest)
  | _ => throw (IO.userError "expected case range fields")

def main : IO Unit := runTuple fun row => do
  let selector :: r :: fields := row | throw (IO.userError "expected selector and rune")
  let ranges ← decode fields
  let span := lookupCaseRange r ranges
  let found := span.elim "nil" fun s => s!"{s.lo}:{s.hi}:{s.upper}:{s.lower}:{s.title}"
  let converted := (convertCase selector r span).elim "panic" toString
  let (mapped, hadMapping) := toWithRanges selector r ranges
  return s!"{found} {converted} {mapped} {hadMapping} {specialToUpper ranges r} {specialToLower ranges r} {specialToTitle ranges r}"
