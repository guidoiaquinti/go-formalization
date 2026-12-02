import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes

private def decryptBackward (decrypt : BitVec 128 → Option (BitVec 128)) (iv : BitVec 128) :
    List (BitVec 128) → Option (List (BitVec 128))
  | [] => some []
  | [block] => (decrypt block).map fun plain => [plain ^^^ iv]
  | block :: previous :: rest => do
    let plain ← decrypt block
    let remaining ← decryptBackward decrypt iv (previous :: rest)
    return (plain ^^^ previous) :: remaining

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:104–128.
The last ciphertext block becomes the next IV. Decryption walks backwards,
so the preceding ciphertext remains available when the buffers coincide. -/
def cryptBlocksDecGeneric (decrypt : BitVec 128 → Option (BitVec 128))
    (iv : BitVec 128) (ciphertext : List (BitVec 128)) :
    Except String (List (BitVec 128) × BitVec 128) :=
  match ciphertext.reverse with
  | [] => .error "empty"
  | last :: rest =>
    match decryptBackward decrypt iv (last :: rest) with
    | none => .error "backend"
    | some plaintext => .ok (plaintext.reverse, last)

theorem cryptBlocksDecGeneric_empty (decrypt : BitVec 128 → Option (BitVec 128))
    (iv : BitVec 128) :
    cryptBlocksDecGeneric decrypt iv [] = .error "empty" := rfl

theorem cryptBlocksDecGeneric_single (decrypt : BitVec 128 → Option (BitVec 128))
    (iv ciphertext plain : BitVec 128) (success : decrypt ciphertext = some plain) :
    cryptBlocksDecGeneric decrypt iv [ciphertext] = .ok ([plain ^^^ iv], ciphertext) := by
  simp [cryptBlocksDecGeneric, decryptBackward, success]

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc_noasm.go:13–15. -/
def cryptBlocksDec := cryptBlocksDecGeneric

theorem cryptBlocksDec_forward (decrypt : BitVec 128 → Option (BitVec 128))
    (iv : BitVec 128) (blocks : List (BitVec 128)) :
    cryptBlocksDec decrypt iv blocks = cryptBlocksDecGeneric decrypt iv blocks := rfl

end GoLean.Crypto.Internal.Fips140.Aes
