import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

private def fieldMultiply (x h : BitVec 128) : BitVec 128 :=
  ((List.range 128).foldl (fun (acc, v) i =>
    let acc := if x.getLsbD (127 - i) then acc ^^^ v else acc
    let shifted := v >>> 1
    let next := if v.getLsbD 0 then shifted ^^^ 0xe1000000000000000000000000000000
      else shifted
    (acc, next)) ((0 : BitVec 128), h)).1

private def pack (bytes : List (BitVec 8)) : BitVec 128 :=
  bytes.foldl (fun word byte => (word <<< 8) ||| byte.zeroExtend 128) 0

private def hashNonce (key : BitVec 128) (nonce : List (BitVec 8)) : BitVec 128 :=
  ((List.range ((nonce.length + 15) / 16)).foldl (fun acc i =>
    let chunk := (nonce.drop (i * 16)).take 16
    let block := pack (chunk ++ List.replicate (16 - chunk.length) 0)
    fieldMultiply (acc ^^^ block) key) 0)

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_generic.go:49–66.
The caller supplies a zeroed counter and a valid hash key. GHASH uses
bit-serial field multiplication and zero padding for the partial block. -/
def deriveCounterGeneric (key : BitVec 128) (nonce : List (BitVec 8)) : BitVec 128 :=
  if nonce.length = 12 then (pack nonce <<< 32) ||| 1
  else
    let size := (BitVec.ofNat 64 (nonce.length * 8)).zeroExtend 128
    fieldMultiply (hashNonce key nonce ^^^ size) key

theorem deriveCounterGeneric_standard (key : BitVec 128) (nonce : List (BitVec 8))
    (standard : nonce.length = 12) :
    deriveCounterGeneric key nonce = (pack nonce <<< 32) ||| 1 := by
  simp [deriveCounterGeneric, standard]

theorem deriveCounterGeneric_empty (key : BitVec 128) :
    deriveCounterGeneric key [] = 0 := by
  have invariant : ∀ (bits : List Nat) (v : BitVec 128),
      (bits.foldl (fun (acc, v) _ =>
        (acc, if v.getLsbD 0 then (v >>> 1) ^^^ 0xe1000000000000000000000000000000
          else v >>> 1)) ((0 : BitVec 128), v)).1 = 0 := by
    intro bits
    induction bits with
    | nil => intro v; rfl
    | cons i rest ih => intro v; exact ih _
  simpa [deriveCounterGeneric, hashNonce, fieldMultiply] using invariant (List.range 128) key

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
