import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.Bounded

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let width :: bound :: words := row | throw (IO.userError "expected width, bound and words")
  let draws := words.map Int.toNat
  let (value, pulls) ← match width with
    | 31 => pure (randInt31n bound draws)
    | 63 => pure (randInt63n bound draws)
    | _ => throw (IO.userError "expected word width 31 or 63")
  return s!"{value.elim "panic" toString} {pulls}"
