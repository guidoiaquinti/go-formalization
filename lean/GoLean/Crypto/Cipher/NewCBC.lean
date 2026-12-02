import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Cipher

inductive CBCInitFailure where
  | blockSize (call : Nat)
  | allocation

structure CBCInit where
  blockSize : Int
  iv : Option (List (BitVec 8))
  scratch : List (BitVec 8)

/-- Go 1.27.0 crypto/cipher/cbc.go:29–36. The IV argument is its value
after the first BlockSize callback and before the second. The result
counts the callbacks attempted. IV storage is represented by cloned values. -/
def newCBC (first second : Option Int) (iv : Option (List (BitVec 8))) :
    Except CBCInitFailure CBCInit × Nat :=
  match first with
  | none => (.error (.blockSize 1), 1)
  | some cached =>
    match second with
    | none => (.error (.blockSize 2), 2)
    | some size =>
      if size < 0 then (.error .allocation, 2)
      else (.ok ⟨cached, iv, List.replicate size.toNat 0⟩, 2)

theorem newCBC_firstPanic (second : Option Int) (iv : Option (List (BitVec 8))) :
    newCBC none second iv = (.error (.blockSize 1), 1) := rfl

theorem newCBC_distinctSizes (cached scratch : Int) (iv : Option (List (BitVec 8)))
    (nonnegative : ¬ scratch < 0) :
    newCBC (some cached) (some scratch) iv =
      (.ok ⟨cached, iv, List.replicate scratch.toNat 0⟩, 2) := by
  simp [newCBC, nonnegative]

end GoLean.Crypto.Cipher
