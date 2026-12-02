import GoLean.Crypto.Internal.Fips140.Aes.ExpandKeyGeneric

namespace GoLean.Crypto.Internal.Fips140.Aes

/-- Go 1.27.0 crypto/internal/fips140/aes/aes.go:82–92.
The initialized round count is fed into the generic expansion. Key words
are the big-endian decoding of the complete four-byte groups in the key. -/
def newBlockExpanded (oldRounds byteLength : Nat) (key : Array (BitVec 32)) :
    Nat × (Array (BitVec 32) × Array (BitVec 32)) :=
  let rounds := match byteLength with
    | 16 => 10
    | 24 => 12
    | 32 => 14
    | _ => oldRounds
  (rounds, expandKeyGeneric rounds key)

theorem newBlockExpanded_aes128 (oldRounds : Nat) (key : Array (BitVec 32)) :
    newBlockExpanded oldRounds 16 key = (10, expandKeyGeneric 10 key) := rfl

theorem newBlockExpanded_aes192 (oldRounds : Nat) (key : Array (BitVec 32)) :
    newBlockExpanded oldRounds 24 key = (12, expandKeyGeneric 12 key) := rfl

theorem newBlockExpanded_aes256 (oldRounds : Nat) (key : Array (BitVec 32)) :
    newBlockExpanded oldRounds 32 key = (14, expandKeyGeneric 14 key) := rfl

end GoLean.Crypto.Internal.Fips140.Aes
