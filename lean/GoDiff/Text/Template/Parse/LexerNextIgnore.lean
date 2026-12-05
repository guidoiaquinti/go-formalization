import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.LexerNextIgnore

open GoLean.Text.Template.Parse

private def stateWire (result : Option (RuneLexer width (LexerTokenStart width Nat))) : String :=
  result.elim "nil" fun new =>
    s!"{new.pos},{new.line.toInt},{new.atEOF},{new.untouched.start},{new.untouched.startLine.toInt},{new.untouched.untouched == 1}"

def main : IO Unit := runTuple fun row => do
  let present :: pos :: line :: eof :: size :: start :: startLine :: bytes := row |
    throw (IO.userError "expected lexer profile")
  let lexer := if present == 0 then none
    else some (⟨bytes.map Int.toNat, pos, BitVec.ofInt size.toNat line, eof != 0,
      ⟨start, BitVec.ofInt size.toNat startLine, 1⟩⟩ : RuneLexer size.toNat (LexerTokenStart size.toNat Nat))
  let (rune, advanced) := lexerNext lexer
  let (panicked, ignored) := lexerIgnore lexer
  return rune.elim "panic" toString ++ "|" ++ stateWire advanced ++ "~" ++
    (if panicked then "panic" else "ok") ++ "|" ++ stateWire ignored
