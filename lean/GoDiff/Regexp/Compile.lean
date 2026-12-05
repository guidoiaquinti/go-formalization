import GoDiff.Math.Bits.Tuple
import GoLean.Regexp.Compile

open GoLean.Regexp.Compilation

private def words (xs : Bytes) : String := "[" ++ String.intercalate "," (xs.map toString) ++ "]"
private def flag (b : Bool) : Nat := if b then 1 else 0
private def render (r : Result) : String :=
  s!"{words r.expression} {r.instructionCount} {r.start} {r.programCaptures} {flag r.onePass} {r.captureCount} {String.intercalate "," (r.names.toList.map words)} {r.conditions} {flag r.longest} {r.matchCaptures} {r.minimumInput} {words r.literalPrefix} {flag r.prefixComplete} {r.prefixEnd} {r.prefixRune} {r.backtrackingLimit} {r.pool}"

private def result (r : Except Bytes Result) : String :=
  match r with
  | .ok value => render value
  | .error e => words e

def main : IO Unit := runTuple fun row => do
  let mode :: longest :: raw := row
    | throw (IO.userError "expected regexp pattern fixture")
  let catalog : GoLean.Regexp.Syntax.UnicodeClasses.Catalog := ⟨[], [], []⟩
  let expr := raw.map Int.toNat
  let old := (regexpCompile catalog [111,108,100]).toOption.getD default
  let (err, changed) := unmarshalText catalog expr old
  return String.intercalate " | " [result (compile catalog expr mode.toNat (longest = 1)),
    result (regexpCompile catalog expr), result (regexpCompilePOSIX catalog expr),
    result (mustCompile catalog expr), result (mustCompilePOSIX catalog expr),
    s!"{(err.map words).getD "nil"} {render changed}"]
