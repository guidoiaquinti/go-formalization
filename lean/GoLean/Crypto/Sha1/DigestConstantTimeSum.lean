import GoLean.Crypto.Sha1.DigestConstSum
import GoLean.Crypto.Sha1.DigestWrite

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:201–205, with FIPS-only mode disabled.
Finalization works on a copy. The result includes the original chaining
words and buffer so that receiver preservation is explicit. -/
def digestConstantTimeSum (initial : List (BitVec 8)) (words : ChainingWords)
    (buffer : Md5.WriteBuffer) : List (BitVec 8) × ChainingWords × Md5.WriteBuffer :=
  let copy := digestConstSum words buffer.scratch.toArray (BitVec.ofNat 8 buffer.buffered)
    buffer.length
  (initial ++ copy.digest, words, buffer)

theorem digestConstantTimeSum_preservesReceiver (initial : List (BitVec 8))
    (words : ChainingWords) (buffer : Md5.WriteBuffer) :
    (digestConstantTimeSum initial words buffer).2 = (words, buffer) := rfl

theorem digestConstantTimeSum_preservesPrefix (initial : List (BitVec 8))
    (words : ChainingWords) (buffer : Md5.WriteBuffer) :
    (digestConstantTimeSum initial words buffer).1.take initial.length = initial := by
  simp [digestConstantTimeSum]

end GoLean.Crypto.Sha1
