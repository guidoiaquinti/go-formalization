import GoLean.Crypto.Internal.Fips140.Aes.Gcm.ShiftLeft

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Shift the block and apply the CMAC reduction in its last byte. -/
def doubleSubkey (block : List (BitVec 8)) : List (BitVec 8) :=
  let (carry, shifted) := shiftLeft block
  match shifted.reverse with
  | [] => []
  | last :: rest => ((last ^^^ (carry * 0x87)) :: rest).reverse

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/cmac.go:30–38.
The encryption primitive is supplied as a parameter. -/
def deriveSubkeys (encrypt : List (BitVec 8) → List (BitVec 8))
    (previousFirst : List (BitVec 8)) : List (BitVec 8) × List (BitVec 8) :=
  let first := doubleSubkey (encrypt previousFirst)
  (first, doubleSubkey first)

theorem deriveSubkeys_second (encrypt : List (BitVec 8) → List (BitVec 8))
    (previousFirst : List (BitVec 8)) :
    (deriveSubkeys encrypt previousFirst).2 = doubleSubkey (deriveSubkeys encrypt previousFirst).1 := rfl

theorem deriveSubkeys_reduction :
    deriveSubkeys id (0x80 :: List.replicate 15 0) =
      (List.replicate 15 0 ++ [0x87], List.replicate 14 0 ++ [1, 0x0e]) := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/cmac.go:24–28.
A nil block panics at the copy, represented by none. -/
def newCMAC (block : Option α) (encrypt : α → List (BitVec 8) → List (BitVec 8)) :
    Option (α × List (BitVec 8) × List (BitVec 8)) :=
  block.map fun state => (state, deriveSubkeys (encrypt state) (List.replicate 16 0))

theorem newCMAC_nil (encrypt : α → List (BitVec 8) → List (BitVec 8)) :
    newCMAC none encrypt = none := rfl

theorem newCMAC_initialized (block : α)
    (encrypt : α → List (BitVec 8) → List (BitVec 8)) :
    newCMAC (some block) encrypt =
      some (block, deriveSubkeys (encrypt block) (List.replicate 16 0)) := rfl

structure CounterKDFState (α : Type u) where
  mac : α × List (BitVec 8) × List (BitVec 8)

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/ctrkdf.go:27–29.
Stores the initialized CMAC value in the returned counter KDF. -/
def newCounterKDF (block : Option α) (encrypt : α → List (BitVec 8) → List (BitVec 8)) :
    Option (CounterKDFState α) :=
  (newCMAC block encrypt).map CounterKDFState.mk

theorem newCounterKDF_mac (block : Option α) (encrypt : α → List (BitVec 8) → List (BitVec 8)) :
    (newCounterKDF block encrypt).map CounterKDFState.mac = newCMAC block encrypt := by
  cases block <;> rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
