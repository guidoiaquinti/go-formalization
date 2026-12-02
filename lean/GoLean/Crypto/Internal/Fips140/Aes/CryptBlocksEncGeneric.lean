import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:50–64.
The caller supplies complete blocks and an AES primitive. The result is
the destination blocks and updated IV. -/
def cryptBlocksEncGeneric (encrypt : BitVec 128 → Option (BitVec 128)) (iv : BitVec 128) :
    List (BitVec 128) → Option (List (BitVec 128) × BitVec 128)
  | [] => some ([], iv)
  | block :: rest => do
    let encrypted ← encrypt (block ^^^ iv)
    let (tail, finalIV) ← cryptBlocksEncGeneric encrypt encrypted rest
    return (encrypted :: tail, finalIV)

theorem cryptBlocksEncGeneric_empty (encrypt : BitVec 128 → Option (BitVec 128)) (iv : BitVec 128) :
    cryptBlocksEncGeneric encrypt iv [] = some ([], iv) := rfl

theorem cryptBlocksEncGeneric_single (encrypt : BitVec 128 → Option (BitVec 128))
    (iv block encrypted : BitVec 128) (success : encrypt (block ^^^ iv) = some encrypted) :
    cryptBlocksEncGeneric encrypt iv [block] = some ([encrypted], encrypted) := by
  simp [cryptBlocksEncGeneric, success]

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc_noasm.go:9–11. -/
def cryptBlocksEnc := cryptBlocksEncGeneric

theorem cryptBlocksEnc_forward (encrypt : BitVec 128 → Option (BitVec 128))
    (iv : BitVec 128) (blocks : List (BitVec 128)) :
    cryptBlocksEnc encrypt iv blocks = cryptBlocksEncGeneric encrypt iv blocks := rfl

end GoLean.Crypto.Internal.Fips140.Aes
