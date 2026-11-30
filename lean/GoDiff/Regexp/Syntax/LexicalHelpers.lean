import GoLean.Regexp.Syntax.LexicalHelpers
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax

private def wire (raw : List Nat) := String.intercalate "," (raw.map toString)

def main : IO Unit := runTuple fun fields => do
  let rune :: words := fields | throw (IO.userError "expected rune and raw bytes")
  let raw ← words.mapM fun n => return (← wordInput 8 n).toNat
  let whole := (checkUTF8 raw).map (fun suffix => "error:" ++ wire suffix) |>.getD "ok"
  let next := match nextRune raw with
    | .error suffix => "error:" ++ wire suffix
    | .ok (rune, rest) => s!"{rune}:{wire rest}"
  let n := parseInt raw
  let r := parseRepeat raw
  return s!"{isalnum rune}|{unhex rune}|{isValidCaptureName raw}|{whole}|{next}|{n.value}:{wire n.rest}:{n.ok}|{r.low}:{r.high}:{wire r.rest}:{r.ok}"
