import GoLean.Crypto.Internal.Fips140.Sha256.Digest

namespace GoLean.Crypto.Sha256

open GoLean.Crypto.Internal.Fips140.Sha256 (Digest Bytes write sum)

-- Go 1.27.0 crypto/sha256/sha256.go:16,34,45,53,65.
-- The executable configuration uses the default internal backend.
def newHash : Digest := Internal.Fips140.Sha256.new256
def new224 : Digest := Internal.Fips140.Sha256.new224
def sum256 (bytes : Bytes) : Option Bytes := sum (write newHash bytes) []
def sum224 (bytes : Bytes) : Option Bytes := sum (write new224 bytes) []

def register (registry : Nat → Option Digest) : Nat → Option Digest := fun id =>
  if id == 4 then some new224
  else if id == 5 then some newHash
  else registry id

theorem newHash_size : Internal.Fips140.Sha256.size newHash = 32 := rfl
theorem new224_size : Internal.Fips140.Sha256.size new224 = 28 := rfl

theorem sum256_abcSize : (sum256 [97,98,99]).map List.length = some 32 := rfl

theorem sum224_abcSize : (sum224 [97,98,99]).map List.length = some 28 := rfl

theorem register_sha2 (prior : Nat → Option Digest) :
    register prior 4 = some new224 ∧ register prior 5 = some newHash := ⟨rfl,rfl⟩

end GoLean.Crypto.Sha256
