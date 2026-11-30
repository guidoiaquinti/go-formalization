import GoLean.Regexp.Syntax.ClassMatch
import GoDiff.Math.Bits.Tuple

open GoLean.Regexp.Syntax

private def showOutcome (result : Option Bool) : String :=
  (result.map toString).getD "panic"

def main : IO Unit := runTuple fun row => do
  let opcode :: query :: runes := row | throw (IO.userError "expected opcode and query")
  let expr : Option ClassExpr ← if opcode == -1 then pure none else do
    let op ← wordInput 8 opcode
    pure (some ⟨op, runes⟩)
  return s!"{showOutcome (isCharClass expr)} {showOutcome (matchRune expr query)}"
