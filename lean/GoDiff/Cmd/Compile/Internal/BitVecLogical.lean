import GoLean.Cmd.Compile.Internal.BitVecLogical
import GoDiff.Math.Bits.Tuple

open GoLean.Cmd.Compile.Internal

private def wire (words : CompileWords) : String :=
  String.intercalate "," (words.map (toString ·.toNat))

def main : IO Unit := runTuple fun row => do
  let n :: i :: m :: raw := row | throw (IO.userError "expected vector dimensions and words")
  let count := (n.toNat + 31) / 32
  let sourceCount := (m.toNat + 31) / 32
  let a ← (raw.take count).mapM (wordInput 32)
  let b ← ((raw.drop count).take count).mapM (wordInput 32)
  let c ← ((raw.drop (2*count)).take sourceCount).mapM (wordInput 32)
  let next := (vecNext a n.toNat i.toNat).map toString |>.getD "-1"
  return String.intercalate "|" [wire (vecCopy a c), wire (vecOr a b), wire (vecAnd a b),
    wire (vecAndNot a b), wire (vecNot a n.toNat), next]
