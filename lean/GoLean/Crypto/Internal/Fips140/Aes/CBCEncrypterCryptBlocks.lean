import GoLean.Crypto.Internal.Fips140.Aes.CryptBlocksEncGeneric
import GoLean.Crypto.Internal.Fips140.Aes.CryptBlocksDecGeneric

namespace GoLean.Crypto.Internal.Fips140.Aes

inductive CBCIndicator where
  | unset | approved | nonApproved
  deriving BEq

def CBCIndicator.recordApproved : CBCIndicator → CBCIndicator
  | .unset => .approved
  | value => value

def cbcValidate (srcLen dstLen : Nat) (overlap : Bool) : Except String Unit :=
  if srcLen % 16 ≠ 0 then .error "crypto/cipher: input not full blocks"
  else if dstLen < srcLen then .error "crypto/cipher: output smaller than input"
  else if overlap then .error "crypto/cipher: invalid buffer overlap"
  else .ok ()

private def cbcCryptBlocks
    (backend : BitVec 128 → List (BitVec 128) → Except String (List (BitVec 128) × BitVec 128))
    (iv : Option (BitVec 128)) (blocks : List (BitVec 128))
    (srcLen dstLen : Nat) (overlap : Bool) (initial : CBCIndicator) :
    Except String (List (BitVec 128) × Option (BitVec 128)) × CBCIndicator :=
  match cbcValidate srcLen dstLen overlap with
  | .error message => (.error message, initial)
  | .ok () =>
    let indicator := initial.recordApproved
    if srcLen = 0 then (.ok ([], iv), indicator)
    else match iv with
    | none => (.error "nil", indicator)
    | some current =>
      ((backend current blocks).map (fun (output, next) => (output, some next)), indicator)

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:26–41.
Buffer lengths and the overlap predicate are supplied by the caller.
A missing IV represents a nil receiver. -/
def cbcEncrypterCryptBlocks (encrypt : BitVec 128 → Option (BitVec 128)) :=
  cbcCryptBlocks fun iv blocks =>
    match cryptBlocksEnc encrypt iv blocks with
    | none => .error "backend"
    | some result => .ok result

theorem cbcEncrypterCryptBlocks_empty (encrypt : BitVec 128 → Option (BitVec 128))
    (iv : Option (BitVec 128)) (dstLen : Nat) (initial : CBCIndicator) :
    cbcEncrypterCryptBlocks encrypt iv [] 0 dstLen false initial =
      (.ok ([], iv), initial.recordApproved) := by
  simp [cbcEncrypterCryptBlocks, cbcCryptBlocks, cbcValidate]

theorem cbcEncrypterCryptBlocks_partial (encrypt : BitVec 128 → Option (BitVec 128))
    (iv : Option (BitVec 128)) (blocks : List (BitVec 128)) (srcLen dstLen : Nat)
    (overlap : Bool) (initial : CBCIndicator) (partialBlock : srcLen % 16 ≠ 0) :
    cbcEncrypterCryptBlocks encrypt iv blocks srcLen dstLen overlap initial =
      (.error "crypto/cipher: input not full blocks", initial) := by
  simp [cbcEncrypterCryptBlocks, cbcCryptBlocks, cbcValidate, partialBlock]

/-- Go 1.27.0 crypto/internal/fips140/aes/cbc.go:80–95 uses the same
validation and early return before forwarding to CBC decryption. -/
def cbcDecrypterCryptBlocks (decrypt : BitVec 128 → Option (BitVec 128)) :=
  cbcCryptBlocks (cryptBlocksDec decrypt)

theorem cbcDecrypterCryptBlocks_empty (decrypt : BitVec 128 → Option (BitVec 128))
    (iv : Option (BitVec 128)) (dstLen : Nat) (initial : CBCIndicator) :
    cbcDecrypterCryptBlocks decrypt iv [] 0 dstLen false initial =
      (.ok ([], iv), initial.recordApproved) := by
  simp [cbcDecrypterCryptBlocks, cbcCryptBlocks, cbcValidate]

theorem cbcDecrypterCryptBlocks_partial (decrypt : BitVec 128 → Option (BitVec 128))
    (iv : Option (BitVec 128)) (blocks : List (BitVec 128)) (srcLen dstLen : Nat)
    (overlap : Bool) (initial : CBCIndicator) (partialBlock : srcLen % 16 ≠ 0) :
    cbcDecrypterCryptBlocks decrypt iv blocks srcLen dstLen overlap initial =
      (.error "crypto/cipher: input not full blocks", initial) := by
  simp [cbcDecrypterCryptBlocks, cbcCryptBlocks, cbcValidate, partialBlock]

end GoLean.Crypto.Internal.Fips140.Aes
