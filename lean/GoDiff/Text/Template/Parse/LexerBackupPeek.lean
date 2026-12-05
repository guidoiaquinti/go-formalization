import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.LexerBackupPeek

open GoLean.Text.Template.Parse

private def stateWire (result : Option (RuneLexer width Nat)) : String :=
  result.elim "nil" fun new =>
    s!"{new.pos},{new.line.toInt},{new.atEOF},{new.untouched == 1}"

def main : IO Unit := runTuple fun row => do
  let present :: pos :: line :: eof :: size :: bytes := row | throw (IO.userError "expected lexer profile")
  let lexer := if present == 0 then none
    else some (⟨bytes.map Int.toNat, pos, BitVec.ofInt size.toNat line, eof != 0, 1⟩ : RuneLexer size.toNat Nat)
  let (panicked, backed) := lexerBackup lexer
  let (rune, peeked) := lexerPeek lexer
  return (if panicked then "panic" else "ok") ++ "|" ++ stateWire backed ++ "~" ++
    rune.elim "panic" toString ++ "|" ++ stateWire peeked
