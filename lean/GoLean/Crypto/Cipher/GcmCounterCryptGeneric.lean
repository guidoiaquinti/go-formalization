import GoLean.Crypto.Cipher.GcmInc32

namespace GoLean.Crypto.Cipher

structure CounterCryptResult where
  short : Bool
  output : List (BitVec 8)
  counter : List (BitVec 8)

private def counterBlocks (encrypt : List (BitVec 8) → List (BitVec 8)) :
    Nat → List (BitVec 8) → List (BitVec 8) → List (BitVec 8) → CounterCryptResult
  | 0, out, _, counter => ⟨false, out, counter⟩
  | _ + 1, out, [], counter => ⟨false, out, counter⟩
  | fuel + 1, out, src, counter =>
    let chunk := src.take 16
    let mask := encrypt counter
    let next := gcmInc32 counter
    if out.length < chunk.length then ⟨true, out, next⟩
    else
      let written := List.zipWith (· ^^^ ·) chunk mask
      let rest := counterBlocks encrypt fuel (out.drop chunk.length) (src.drop 16) next
      { rest with output := written ++ rest.output }

/-- Go 1.27.0 crypto/cipher/gcm.go:330–345. Encryption is supplied as a
16-byte mask callback. The result retains writes and counter increments
that occur before a short-destination panic. -/
def gcmCounterCryptGeneric (encrypt : List (BitVec 8) → List (BitVec 8))
    (out src counter : List (BitVec 8)) : CounterCryptResult :=
  counterBlocks encrypt src.length out src counter

theorem gcmCounterCryptGeneric_empty (encrypt : List (BitVec 8) → List (BitVec 8))
    (out counter : List (BitVec 8)) :
    gcmCounterCryptGeneric encrypt out [] counter = ⟨false, out, counter⟩ := rfl

theorem gcmCounterCryptGeneric_shortFirst (encrypt : List (BitVec 8) → List (BitVec 8))
    (out counter : List (BitVec 8)) (b : BitVec 8) (bs : List (BitVec 8))
    (short : out.length < ((b :: bs).take 16).length) :
    gcmCounterCryptGeneric encrypt out (b :: bs) counter = ⟨true, out, gcmInc32 counter⟩ := by
  unfold gcmCounterCryptGeneric
  simp only [List.length_cons, counterBlocks, ite_eq_left short]

end GoLean.Crypto.Cipher
