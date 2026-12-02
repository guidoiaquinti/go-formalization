import GoLean.Crypto.Sha1.DigestReset
import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Crypto.Sha1

/-- Go 1.27.0 crypto/sha1/sha1.go:69–94. Rejected inputs leave the
receiver unchanged. The full scratch array is restored from valid input. -/
def digestUnmarshalBinary (state : DigestResetState) (input : List (BitVec 8)) :
    DigestResetState × String :=
  if input.take 4 != [115, 104, 97, 1] then (state, "identifier")
  else if input.length != 96 then (state, "size")
  else
    let words := (List.range 5).map fun i =>
      BitVec.ofNat 32 ((GoLean.Encoding.Binary.bigUint32 (input.drop (4 + 4*i))).getD 0)
    let scratch := (input.drop 24).take 64
    let length := (GoLean.Encoding.Binary.bigUint64 (input.drop 88)).getD 0
    (⟨words, scratch, length % 64, BitVec.ofNat 64 length⟩, "ok")

theorem digestUnmarshalBinary_empty (state : DigestResetState) :
    digestUnmarshalBinary state [] = (state, "identifier") := rfl

theorem digestUnmarshalBinary_markerOnly (state : DigestResetState) :
    digestUnmarshalBinary state [115, 104, 97, 1] = (state, "size") := rfl

end GoLean.Crypto.Sha1
