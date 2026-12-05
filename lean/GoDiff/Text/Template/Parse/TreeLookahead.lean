import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TreeLookahead

open GoLean.Text.Template.Parse

private structure Token where
  kind : Int
  pos : Int
  line : Int
  value : List Nat

private def readToken (input : List Int) : IO (Token × List Int) := do
  let kind :: pos :: line :: size :: tail := input | throw (IO.userError "expected token")
  return (⟨kind, pos, line, (tail.take size.toNat).map Int.toNat⟩, tail.drop size.toNat)

private def tokenWire (token : Token) : String :=
  s!"{token.kind},{token.pos},{token.line}:{String.intercalate "," (token.value.map toString)}"

private def resultWire (result : LookaheadResult Token Nat Nat) : String :=
  let returned := result.1.elim "panic" tokenWire
  let state := result.2.elim "nil" fun new =>
    String.intercalate "|" [toString new.peekCount, toString (new.untouched.lexerState.getD 0),
      toString (new.untouched.otherState == 1), tokenWire new.slotZero, tokenWire new.slotOne, tokenWire new.slotTwo]
  returned ++ "|" ++ state

def main : IO Unit := runTuple fun row => do
  let present :: peek :: hasLexer :: lexerAfter :: rest := row | throw (IO.userError "expected lookahead profile")
  let (zero, rest) ← readToken rest
  let (one, rest) ← readToken rest
  let (two, rest) ← readToken rest
  let (fetched, rest) ← readToken rest
  if !rest.isEmpty then throw (IO.userError "unexpected trailing token data")
  let tree := if present == 0 then none
    else some (⟨zero, one, two, peek, ⟨if hasLexer == 0 then none else some 1, 1⟩⟩ : Lookahead Token Nat Nat)
  let fetch : FetchLookahead Token Nat := fun _ => (some fetched, lexerAfter.toNat)
  return resultWire (parseTreeNext tree fetch) ++ "~" ++ resultWire (parseTreePeek tree fetch)
