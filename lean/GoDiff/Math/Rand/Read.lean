import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.Read

open GoLean.Math.Rand

private def observe (source : Nat → Nat) (state : ReadState) (n : Nat) : String × ReadState :=
  let result := randRead source state n
  (String.intercalate "," (result.1.map toString) ++ ":" ++ toString result.2.calls, result.2)

def main : IO Unit := runTuple fun row => do
  let first :: second :: rest := row | throw (IO.userError "expected two lengths and source words")
  let words := rest.map Int.toNat
  let source := fun i => words[i]?.getD 0
  let (a, state) := observe source ⟨0, 0, 0⟩ first.toNat
  let (b, state) := observe source state second.toNat
  let (c, _) := observe source state 15
  return a ++ " " ++ b ++ " " ++ c
