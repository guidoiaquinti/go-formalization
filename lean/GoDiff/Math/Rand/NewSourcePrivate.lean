import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.NewSourcePrivate

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let [seed, index] := row | throw (IO.userError "expected seed and sample index")
  let source := newSourcePrivate seed
  let words :=
    if index < 0 then source.vector
    else [source.vector[0]?.getD 0, source.vector[index.toNat]?.getD 0, source.vector[606]?.getD 0]
  return s!"{source.tap},{source.feed},{source.vector.length}:" ++
    String.intercalate "," (words.map (fun word => toString word.toNat))
