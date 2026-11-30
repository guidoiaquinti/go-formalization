import GoLean.Cmd.Compile.Internal.BitVecConstruct
import GoDiff.Math.Bits.Tuple

open GoLean.Cmd.Compile.Internal

private def wire (words : CompileWords) : String :=
  String.intercalate "," (words.map (toString ·.toNat))

private def vectorWire (v : CompilerVector) : String :=
  s!"{v.bits}:{v.capacity}:{wire v.words}"

def main : IO Unit := runTuple fun row => do
  let n :: count :: take :: raw := row | throw (IO.userError "expected bit length, count and slices")
  let bulk := newCompilerBulk n.toNat count.toNat
  let contents ← raw.mapM (wordInput 32)
  let mut remaining := { bulk with words := contents }
  let mut steps := []
  for _ in List.range take.toNat do
    let some (vector, tail) := compilerBulkNext remaining | throw (IO.userError "insufficient bulk")
    steps := vectorWire vector :: steps
    remaining := tail
  return String.intercalate "|" [vectorWire (newCompilerVector n.toNat),
    s!"{bulk.bits}:{bulk.wordsPerVector}:{bulk.words.length}:{wire bulk.words}",
    String.intercalate "/" steps.reverse, wire remaining.words]
