import GoLean.Math.Big.NatRandom
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.NatRandom

private def emit (r : Receipt) : String :=
  s!"{r.value.elim "exhausted" toString}:{r.draws}"

def main : IO Unit := runTuple fun row => do
  let limit :: bits :: words :: attempts :: raw := row
    | throw (IO.userError "expected random limit, bit length and draws")
  let width := words.toNat
  let groups := (List.range attempts.toNat).map
    fun i => ((raw.drop (i * width)).take width).map Int.toNat
  let nat := if limit ≤ 0 then "-" else emit (natRandom limit.toNat bits.toNat groups)
  return s!"{nat}|{emit (intRand limit bits.toNat groups)}"
