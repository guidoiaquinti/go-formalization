import GoDiff.Math.Bits.Tuple
import GoLean.Math.Rand.SeedRecurrence

open GoLean.Math.Rand

def main : IO Unit := runTuple fun row => do
  let [seed, index, input] := row | throw (IO.userError "expected seed, sample index and input word")
  let old := if index < -1 then none else some (⟨1, 2, []⟩ : SeededSource)
  let result := seedrand (BitVec.ofInt 32 input)
  let observation := (rngSourceSeed old seed).elim "panic" fun source =>
    let words :=
      if index < 0 then source.vector
      else [source.vector[0]?.getD 0, source.vector[index.toNat]?.getD 0, source.vector[606]?.getD 0]
    s!"{source.tap},{source.feed},{source.vector.length}:" ++
      String.intercalate "," (words.map (fun word => toString word.toNat))
  return s!"{result}|{observation}"
