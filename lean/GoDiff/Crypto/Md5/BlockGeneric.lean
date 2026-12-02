import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Md5.BlockGeneric

open GoLean.Crypto.Md5

def main : IO Unit := runTuple fun row => do
  let a :: b :: c :: d :: rest := row | throw (IO.userError "expected four chaining words")
  let state ← ChainingWords.mk <$> wordInput 32 a <*> wordInput 32 b <*> wordInput 32 c <*> wordInput 32 d
  let bytes ← rest.mapM (wordInput 8)
  let result := blockGeneric state bytes
  return s!"{result.a.toNat} {result.b.toNat} {result.c.toNat} {result.d.toNat}"
