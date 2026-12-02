import GoLean.Crypto.Internal.Fips140.Aes.Gcm.NewGCM

import GoLean.Crypto.Internal.Fips140.Aes.Gcm.SetNoncePrefixAndMask

namespace GoLean.Crypto.Internal.Fips140.Aes.Gcm

structure CounterNonceState where
  core : Nat × Int × Int
  prefixReady : Bool := false
  noncePrefix : Nat := 0
  startReady : Bool := false
  start : Nat := 0
  next : Nat := 0

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:80–86. -/
def newGCMForSSH (cipher : Option Nat) : Except String CounterNonceState :=
  (newGCM true cipher 12 16).map fun core => {core := core}

theorem newGCMForSSH_nil : newGCMForSSH none = .error "nil" := rfl

theorem newGCMForSSH_initialized (block : Nat) :
    newGCMForSSH (some block) = .ok ⟨(block, 12, 16), false, 0, false, 0, 0⟩ := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:67–74.
TLS 1.2 starts with an established zero counter origin. -/
def newGCMForTLS12 (cipher : Option Nat) : Except String CounterNonceState :=
  (newGCM true cipher 12 16).map fun core => {core := core, startReady := true}

theorem newGCMForTLS12_nil : newGCMForTLS12 none = .error "nil" := rfl

theorem newGCMForTLS12_initialized (block : Nat) :
    newGCMForTLS12 (some block) = .ok ⟨(block, 12, 16), false, 0, true, 0, 0⟩ := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:54–60.
The general constructor initializes the same state as the SSH constructor. -/
def newGCMWithCounterNonce := newGCMForSSH

theorem newGCMWithCounterNonce_nil : newGCMWithCounterNonce none = .error "nil" :=
  newGCMForSSH_nil

theorem newGCMWithCounterNonce_initialized (block : Nat) :
    newGCMWithCounterNonce (some block) = .ok ⟨(block, 12, 16), false, 0, false, 0, 0⟩ :=
  newGCMForSSH_initialized block

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:157–163.
The prefix, mask and counter are zero until configured or used. -/
def newGCMWithXORCounterNonce (cipher : Option Nat) :
    Except String ((Nat × Int × Int) × NonceMaskState) :=
  (newGCM true cipher 12 16).map fun core => (core, ⟨false, 0, 0, 0⟩)

theorem newGCMWithXORCounterNonce_nil : newGCMWithXORCounterNonce none = .error "nil" := rfl

theorem newGCMWithXORCounterNonce_initialized (block : Nat) :
    newGCMWithXORCounterNonce (some block) = .ok ((block, 12, 16), ⟨false, 0, 0, 0⟩) := rfl

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:169–175 uses
the same initial state as the general XOR-counter constructor. -/
def newGCMForTLS13 := newGCMWithXORCounterNonce

theorem newGCMForTLS13_nil : newGCMForTLS13 none = .error "nil" :=
  newGCMWithXORCounterNonce_nil

theorem newGCMForTLS13_initialized (block : Nat) :
    newGCMForTLS13 (some block) = .ok ((block, 12, 16), ⟨false, 0, 0, 0⟩) :=
  newGCMWithXORCounterNonce_initialized block

/-- Go 1.27.0 crypto/internal/fips140/aes/gcm/gcm_nonces.go:181–187 uses
the same initial state as the general XOR-counter constructor. -/
def newGCMForHPKE := newGCMWithXORCounterNonce

theorem newGCMForHPKE_nil : newGCMForHPKE none = .error "nil" :=
  newGCMWithXORCounterNonce_nil

theorem newGCMForHPKE_initialized (block : Nat) :
    newGCMForHPKE (some block) = .ok ((block, 12, 16), ⟨false, 0, 0, 0⟩) :=
  newGCMWithXORCounterNonce_initialized block

end GoLean.Crypto.Internal.Fips140.Aes.Gcm
