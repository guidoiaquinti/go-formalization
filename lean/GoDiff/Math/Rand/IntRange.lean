import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.IntRange

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let mode :: bound :: words := row | throw (IO.userError "expected mode, bound and words")
  let draws := words.map Int.toNat
  let (value, pulls) ← match mode with
    | 0 => pure (randIntn bound draws)
    | 1 => pure (randInt31nScaled bound.toNat draws)
    | _ => throw (IO.userError "invalid mode")
  return s!"{value.elim "panic" toString} {pulls}"
