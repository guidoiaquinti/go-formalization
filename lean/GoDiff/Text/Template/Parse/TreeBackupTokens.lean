import GoDiff.Math.Bits.Tuple
import GoLean.Text.Template.Parse.TreeBackupTokens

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

private def stateWire (state : Option (BackupTokensState Token Nat)) : String :=
  state.elim "panic" fun result =>
    String.intercalate "|" [toString result.peekCount, toString (result.untouched == 1),
      tokenWire result.slotZero, tokenWire result.slotOne, tokenWire result.slotTwo]

def main : IO Unit := runTuple fun row => do
  let present :: peek :: rest := row | throw (IO.userError "expected backup profile")
  let (zero, rest) ← readToken rest
  let (one, rest) ← readToken rest
  let (two, rest) ← readToken rest
  let (t2, rest) ← readToken rest
  let (t1, rest) ← readToken rest
  if !rest.isEmpty then throw (IO.userError "unexpected trailing token data")
  let tree := if present == 0 then none
    else some (⟨zero, one, two, peek, 1⟩ : BackupTokensState Token Nat)
  return stateWire (parseTreeBackup2 tree t1) ++ "~" ++ stateWire (parseTreeBackup3 tree t2 t1)
