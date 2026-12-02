import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.BlockGeneric

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let a :: b :: c :: d :: e :: rest := row | throw (IO.userError "expected five chaining words")
  let state ← ChainingWords.mk <$> wordInput 32 a <*> wordInput 32 b <*> wordInput 32 c <*>
    wordInput 32 d <*> wordInput 32 e
  let bytes ← rest.mapM (wordInput 8)
  let result := blockGeneric state bytes
  return s!"{result.a.toNat} {result.b.toNat} {result.c.toNat} {result.d.toNat} {result.e.toNat}"
