import GoLean.Compiler.SyntaxTokenHelpers
import GoDiff.Math.Bits.Tuple

open GoLean.Compiler.SyntaxTokenHelpers

def main : IO Unit := runTuple fun row => do
  let [tok, op, mask, rune, a, b, length] := row | throw (IO.userError "expected lexical metadata")
  let id := tok.toNat
  let c ← wordInput 32 rune
  let bits ← wordInput 64 mask
  let fast := (fastTokenString id).getD "-"
  return String.intercalate "|" [tokenString id,operatorString op.toNat,fast,
    toString (tokenContains bits id),toString ((lower c).toInt),toString (isLetter c),
    toString (isDecimal c),toString (isHex c),toString (keywordHash a.toNat b.toNat length.toNat)]
