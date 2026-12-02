import Init.Data.BitVec.Basic

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/cmac.go:71–77.
The tail is processed first, so each byte receives the carry from its right. -/
def shiftLeft : List (BitVec 8) → BitVec 8 × List (BitVec 8)
  | [] => (0, [])
  | byte :: tail =>
    let (carry, shifted) := shiftLeft tail
    (byte >>> 7, ((byte <<< 1) ||| carry) :: shifted)

theorem shiftLeft_length (bytes : List (BitVec 8)) :
    (shiftLeft bytes).2.length = bytes.length := by
  induction bytes with
  | nil => rfl
  | cons byte tail ih => simp [shiftLeft, ih]

theorem shiftLeft_carry (byte : BitVec 8) (tail : List (BitVec 8)) :
    (shiftLeft (byte :: tail)).1 = byte >>> 7 := rfl

theorem shiftLeft_reference :
    shiftLeft [0x80, 0x7f, 0x80] = (1, [0, 0xff, 0]) := rfl

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
