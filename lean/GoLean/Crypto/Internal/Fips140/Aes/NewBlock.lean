import GoLean.Crypto.Internal.Fips140.Aes.NewBlockExpanded
import GoLean.Math.Bits.Reversal

namespace GoLean.Crypto.Internal.Fips140.Aes

abbrev KeySchedules := Array (BitVec 32) × Array (BitVec 32)

def reverseScheduleBytes (schedules : KeySchedules) : KeySchedules :=
  (schedules.1.map GoLean.Math.Bits.reverseBytes32,
    schedules.2.map GoLean.Math.Bits.reverseBytes32)

/-- Go 1.27.0 crypto/internal/fips140/aes/aes_asm.go:59–75.
The destination is represented by its updated round count and schedules.
Assembly key expansion is supplied independently of the generic expansion. -/
def newBlock (accelerated : Bool) (expandAssembly : Nat → Array (BitVec 32) → KeySchedules)
    (oldRounds byteLength : Nat) (key : Array (BitVec 32)) : Nat × KeySchedules :=
  let rounds := match byteLength with
    | 16 => 10
    | 24 => 12
    | 32 => 14
    | _ => oldRounds
  (rounds, if accelerated then expandAssembly rounds key else expandKeyGeneric rounds key)

theorem newBlock_generic (expandAssembly : Nat → Array (BitVec 32) → KeySchedules)
    (oldRounds byteLength : Nat) (key : Array (BitVec 32)) :
    newBlock false expandAssembly oldRounds byteLength key =
      newBlockExpanded oldRounds byteLength key := rfl

theorem newBlock_assembly256 (expandAssembly : Nat → Array (BitVec 32) → KeySchedules)
    (oldRounds : Nat) (key : Array (BitVec 32)) :
    newBlock true expandAssembly oldRounds 32 key = (14, expandAssembly 14 key) := rfl

end GoLean.Crypto.Internal.Fips140.Aes
