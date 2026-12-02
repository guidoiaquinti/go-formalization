import GoLean.Crypto.Des.CryptBlock

namespace GoLean.Crypto.Des

private def tripleWord (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) : BitVec 64 :=
  let (l, r) := initialHalves word
  let (l, r) := pairedRounds box l r first
  let (r, l) := pairedRounds box r l middle
  let (l, r) := pairedRounds box l r last
  finalWord l r

def tripleEncryptWord (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) : BitVec 64 :=
  tripleWord box word (first.take 16) (middle.take 16).reverse (last.take 16)

def tripleDecryptWord (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) : BitVec 64 :=
  tripleWord box word (last.take 16).reverse (middle.take 16) (first.take 16).reverse

private def tripleCipher (transform : (Nat → Nat → BitVec 32) → BitVec 64 →
    List (BitVec 64) → List (BitVec 64) → List (BitVec 64) → BitVec 64)
    (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) (src dst : Nat) (overlap : Bool) :
    Except String (BitVec 64) :=
  if src < 8 then .error "crypto/des: input not full block"
  else if dst < 8 then .error "crypto/des: output not full block"
  else if overlap then .error "crypto/des: invalid buffer overlap"
  else .ok (transform box word first middle last)

/-- Go 1.27.0 crypto/des/cipher.go:97–130 uses the same block halves
across three stages, swapping the halves for the middle stage. -/
def tripleDESCipherEncrypt := tripleCipher tripleEncryptWord

/-- Go 1.27.0 crypto/des/cipher.go:132–164 reads the third and first
schedules backward and the middle schedule forward. -/
def tripleDESCipherDecrypt := tripleCipher tripleDecryptWord

theorem tripleDESCipherEncrypt_shortSource (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) (src dst : Nat) (overlap : Bool) (short : src < 8) :
    tripleDESCipherEncrypt box word first middle last src dst overlap =
      .error "crypto/des: input not full block" := by
  simp [tripleDESCipherEncrypt, tripleCipher, short]

theorem tripleDESCipherEncrypt_exactBlock (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) :
    tripleDESCipherEncrypt box word first middle last 8 8 false =
      .ok (tripleEncryptWord box word first middle last) := rfl

theorem tripleDESCipherDecrypt_shortSource (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) (src dst : Nat) (overlap : Bool) (short : src < 8) :
    tripleDESCipherDecrypt box word first middle last src dst overlap =
      .error "crypto/des: input not full block" := by
  simp [tripleDESCipherDecrypt, tripleCipher, short]

theorem tripleDESCipherDecrypt_exactBlock (box : Nat → Nat → BitVec 32) (word : BitVec 64)
    (first middle last : List (BitVec 64)) :
    tripleDESCipherDecrypt box word first middle last 8 8 false =
      .ok (tripleDecryptWord box word first middle last) := rfl

end GoLean.Crypto.Des
