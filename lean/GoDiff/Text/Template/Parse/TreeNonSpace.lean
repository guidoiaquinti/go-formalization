import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TreeNonSpace

open GoLean.Text.Template.Parse

private structure Token where
  kind : Int
  pos : Int
  line : Int
  value : List Nat

private def readToken (input : List Int) : IO (Token × List Int) := do
  let kind :: pos :: line :: size :: tail := input | throw (IO.userError "expected token")
  return (⟨kind, pos, line, (tail.take size.toNat).map Int.toNat⟩, tail.drop size.toNat)

private def readTransitions : Nat → List Int → IO (List (Token × Nat))
  | 0, [] => pure []
  | 0, _ :: _ => throw (IO.userError "unexpected trailing token data")
  | _ + 1, [] => throw (IO.userError "expected a lexer state")
  | count + 1, state :: rest => do
    let (token, rest) ← readToken rest
    return (token, state.toNat) :: (← readTransitions count rest)

private def tokenWire (token : Token) : String :=
  s!"{token.kind},{token.pos},{token.line}:{String.intercalate "," (token.value.map toString)}"

private def resultWire (result : LookaheadResult Token Nat Nat) : String :=
  let returned := result.1.elim "panic" tokenWire
  let state := result.2.elim "nil" fun new =>
    String.intercalate "|" [toString new.peekCount, toString (new.untouched.lexerState.getD 0),
      toString (new.untouched.otherState == 1), tokenWire new.slotZero, tokenWire new.slotOne, tokenWire new.slotTwo]
  returned ++ "|" ++ state

def main : IO Unit := runTuple fun row => do
  let present :: peek :: hasLexer :: fetchCount :: rest := row | throw (IO.userError "expected lookahead profile")
  let (zero, rest) ← readToken rest
  let (one, rest) ← readToken rest
  let (two, rest) ← readToken rest
  let transitions ← readTransitions fetchCount.toNat rest
  let tree := if present == 0 then none
    else some (⟨zero, one, two, peek, ⟨if hasLexer == 0 then none else some 1, 1⟩⟩ : Lookahead Token Nat Nat)
  let fetch : FetchLookahead Token Nat := fun state =>
    match transitions[state - 1]? with
    | none => (none, state)
    | some (token, next) => (some token, next)
  let fuel := fetchCount.toNat + 4
  return resultWire (parseTreeNextNonSpace Token.kind fetch fuel tree) ++ "~" ++
    resultWire (parseTreePeekNonSpace tree Token.kind fetch fuel)
