import GoLean.Crypto.Internal.Fips140.Aes.NewBlock

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes_asm.go:22 and
aes_arm64.s:116–283. Models the schedule words stored in the little-endian
assembly layout. ARM64 permits omitting the decryption destination. -/
def expandKeyAsm (rounds : Nat) (key : Array (BitVec 32)) (writeDecryption : Bool) :
    Array (BitVec 32) × Option (Array (BitVec 32)) :=
  let (enc, dec) := expandKeyGeneric rounds key
  let reverseWord := GoLean.Math.Bits.reverseBytes32
  (enc.map reverseWord, if writeDecryption then some (dec.map reverseWord) else none)

theorem expandKeyAsm_layout (rounds : Nat) (key : Array (BitVec 32)) :
    expandKeyAsm rounds key true =
      let schedules := reverseScheduleBytes (expandKeyGeneric rounds key)
      (schedules.1, some schedules.2) := rfl

theorem expandKeyAsm_omitDecryption (rounds : Nat) (key : Array (BitVec 32)) :
    expandKeyAsm rounds key false = ((expandKeyAsm rounds key true).1, none) := rfl

end GoLean.Crypto.Internal.Fips140.Aes
