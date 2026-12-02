import GoLean.Crypto.Sha1.BlockGeneric
import GoLean.Encoding.Binary.EndianPut

namespace GoLean.Crypto.Sha1

private def signMask (value : BitVec 8) : BitVec 8 :=
  if value.getLsbD 7 then 0xff else 0

private def wordBytes (word : BitVec 32) : List (BitVec 8) :=
  (GoLean.Encoding.Binary.bigPutUint32 word (List.replicate 4 0)).2

private def digestBytes (s : ChainingWords) : List (BitVec 8) :=
  wordBytes s.a ++ wordBytes s.b ++ wordBytes s.c ++ wordBytes s.d ++ wordBytes s.e

structure ConstSumResult where
  digest : List (BitVec 8)
  words : ChainingWords
  scratch : List (BitVec 8)

/-- Go 1.27.0 crypto/sha1/sha1.go:207–269, with FIPS-only mode disabled.
The scratch array has 64 bytes and the buffered count is below 64.
Both blocks are compressed. The byte mask selects the returned digest,
while the receiver retains the state after the second compression. -/
def digestConstSum (state : ChainingWords) (scratch : Array (BitVec 8))
    (buffered : BitVec 8) (length : BitVec 64) : ConstSumResult :=
  let encoded := (GoLean.Encoding.Binary.bigPutUint64 (length <<< 3)
    (List.replicate 8 0)).2.toArray
  let oneBlock := signMask (buffered - 56)
  let (separator, reversed) := (List.range 64).foldl (fun (separator, bytes) i =>
    let mask := signMask (BitVec.ofNat 8 i - buffered)
    let byte := (~~~mask &&& separator) ||| (mask &&& scratch[i]!)
    let byte := if i < 56 then byte else byte ||| (oneBlock &&& encoded[i-56]!)
    (separator &&& mask, byte :: bytes)) (0x80, [])
  let first := blockGeneric state reversed.reverse
  let secondBlock := (separator :: List.replicate 55 0) ++ encoded.toList
  let second := blockGeneric first secondBlock
  let packed := (digestBytes first).zipWith
    (fun a b => (oneBlock &&& a) ||| (~~~oneBlock &&& b)) (digestBytes second)
  ⟨packed, second, secondBlock⟩

theorem digestConstSum_digestLength (state : ChainingWords) (scratch : Array (BitVec 8))
    (buffered : BitVec 8) (length : BitVec 64) :
    (digestConstSum state scratch buffered length).digest.length = 20 := rfl

end GoLean.Crypto.Sha1
