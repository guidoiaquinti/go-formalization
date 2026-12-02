import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.Sha1.DigestConstSum

open GoLean.Crypto.Sha1

def main : IO Unit := runTuple fun row => do
  let a :: b :: c :: d :: e :: length :: rest := row | throw (IO.userError "expected digest state")
  let state ← ChainingWords.mk <$> wordInput 32 a <*> wordInput 32 b <*> wordInput 32 c <*>
    wordInput 32 d <*> wordInput 32 e
  let length ← wordInput 64 length
  let scratch ← rest.mapM (wordInput 8)
  let result := digestConstSum state scratch.toArray (BitVec.ofNat 8 (length.toNat % 64)) length
  let words := result.words
  let bytes := result.digest ++ result.scratch
  return s!"{words.a.toNat} {words.b.toNat} {words.c.toNat} {words.d.toNat} {words.e.toNat} " ++
    String.intercalate " " (bytes.map (fun b => toString b.toNat))
