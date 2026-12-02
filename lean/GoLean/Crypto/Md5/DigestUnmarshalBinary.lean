import GoLean.Crypto.Md5.DigestReset
import GoLean.Encoding.Binary.EndianRead

namespace GoLean.Crypto.Md5

/-- Go 1.27.0 crypto/md5/md5.go:81–105. Rejected inputs leave the
receiver unchanged. The full scratch array is restored from valid input. -/
def digestUnmarshalBinary (state : DigestResetState) (input : List (BitVec 8)) :
    DigestResetState × String :=
  if input.take 4 != [109, 100, 53, 1] then (state, "identifier")
  else if input.length != 92 then (state, "size")
  else
    let words := (List.range 4).map fun i =>
      BitVec.ofNat 32 ((GoLean.Encoding.Binary.bigUint32 (input.drop (4 + 4*i))).getD 0)
    let scratch := (input.drop 20).take 64
    let length := (GoLean.Encoding.Binary.bigUint64 (input.drop 84)).getD 0
    (⟨words, scratch, length % 64, BitVec.ofNat 64 length⟩, "ok")

theorem digestUnmarshalBinary_empty (state : DigestResetState) :
    digestUnmarshalBinary state [] = (state, "identifier") := rfl

theorem digestUnmarshalBinary_markerOnly (state : DigestResetState) :
    digestUnmarshalBinary state [109, 100, 53, 1] = (state, "size") := rfl

end GoLean.Crypto.Md5
