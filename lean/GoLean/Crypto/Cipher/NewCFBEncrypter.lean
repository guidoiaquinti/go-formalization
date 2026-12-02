import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

inductive CFBInitFailure where
  | prohibited
  | callback
  | invalidIV
  deriving DecidableEq

structure CFBInit where
  next : List (BitVec 8)
  out : List (BitVec 8)
  outUsed : Nat
  decrypt : Bool

/-- Go 1.27.0 crypto/cipher/cfb.go:86–102. Samples BlockSize, validates
the IV, and initializes the requested feedback direction. -/
def newCFB (decrypt : Bool) (blockSize : Option Int) (iv : List (BitVec 8)) :
    Except CFBInitFailure CFBInit × Nat :=
  match blockSize with
  | none => (.error .callback, 1)
  | some size =>
    if (iv.length : Int) = size then (.ok ⟨iv, List.replicate size.toNat 0, size.toNat, decrypt⟩, 1)
    else (.error .invalidIV, 1)

private def initCFB (decrypt fips : Bool) (blockSize : Option Int) (iv : List (BitVec 8)) :
    Except CFBInitFailure CFBInit × Nat :=
  if fips then (.error .prohibited, 0) else newCFB decrypt blockSize iv

theorem newCFB_initial (decrypt : Bool) (iv : List (BitVec 8)) :
    newCFB decrypt (some iv.length) iv =
      (.ok ⟨iv, List.replicate iv.length 0, iv.length, decrypt⟩, 1) := by
  simp [newCFB]

theorem newCFB_mismatch (decrypt : Bool) (size : Int) (iv : List (BitVec 8))
    (different : (iv.length : Int) ≠ size) :
    newCFB decrypt (some size) iv = (.error .invalidIV, 1) := by
  simp [newCFB, different]

/-- Go 1.27.0 crypto/cipher/cfb.go:63–68,86–102. Checks FIPS-only mode
before sampling BlockSize. A successful construction snapshots the IV. -/
def newCFBEncrypter := initCFB false

/-- Go 1.27.0 crypto/cipher/cfb.go:79–84,86–102 selects decryption feedback. -/
def newCFBDecrypter := initCFB true

theorem newCFBEncrypter_fips (size : Option Int) (iv : List (BitVec 8)) :
    newCFBEncrypter true size iv = (.error .prohibited, 0) := rfl

theorem newCFBEncrypter_initial (iv : List (BitVec 8)) :
    newCFBEncrypter false (some iv.length) iv =
      (.ok ⟨iv, List.replicate iv.length 0, iv.length, false⟩, 1) := by
  simp [newCFBEncrypter, initCFB, newCFB]

theorem newCFBDecrypter_fips (size : Option Int) (iv : List (BitVec 8)) :
    newCFBDecrypter true size iv = (.error .prohibited, 0) := rfl

theorem newCFBDecrypter_initial (iv : List (BitVec 8)) :
    newCFBDecrypter false (some iv.length) iv =
      (.ok ⟨iv, List.replicate iv.length 0, iv.length, true⟩, 1) := by
  simp [newCFBDecrypter, initCFB, newCFB]

end GoLean.Crypto.Cipher
