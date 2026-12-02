import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

inductive OFBFailure where
  | prohibited
  | callback
  | invalidIV

structure OFBInit where
  feedback : List (BitVec 8)
  output : List (BitVec 8)
  capacity : Nat
  used : Nat

/-- Go 1.27.0 crypto/cipher/ofb.go:31–53 and ctr.go:30.
A successful constructor copies the IV and reserves an empty output
buffer with capacity at least both 512 and the block size. -/
def newOFB (fips : Bool) (blockSize : Option Int) (iv : List (BitVec 8)) :
    Except OFBFailure OFBInit × Nat :=
  if fips then (.error .prohibited, 0)
  else
    match blockSize with
    | none => (.error .callback, 1)
    | some size =>
      if (iv.length : Int) = size then (.ok ⟨iv, [], max 512 size.toNat, 0⟩, 1)
      else (.error .invalidIV, 1)

theorem newOFB_fips (size : Option Int) (iv : List (BitVec 8)) :
    newOFB true size iv = (.error .prohibited, 0) := rfl

theorem newOFB_initial (iv : List (BitVec 8)) :
    newOFB false (some iv.length) iv = (.ok ⟨iv, [], max 512 iv.length, 0⟩, 1) := by
  simp [newOFB]

end GoLean.Crypto.Cipher
