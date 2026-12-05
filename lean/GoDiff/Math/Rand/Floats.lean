import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.Floats

open GoLean.Math.Rand

private def render (result : FloatResult) : String :=
  s!"{result.1.elim "panic" toString} {result.2}"

def main : IO Unit := runTuple fun row => do
  let 0 :: words := row | throw (IO.userError "expected marker followed by Int63 replies")
  let draws := words.map Int.toNat
  return render (randFloat64 draws) ++ "|" ++ render (randFloat32 draws)
