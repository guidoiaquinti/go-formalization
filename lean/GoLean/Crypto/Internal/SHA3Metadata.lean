namespace GoLean.Crypto.Internal.SHA3Metadata

structure Digest where
  size : Nat := 0
  rate : Nat := 0
  separator : Nat := 0
  input : List Nat := []
  deriving DecidableEq

-- Go 1.27.0 crypto/internal/fips140/sha3/hashes.go:8–25,44–52.
def new224 : Digest := ⟨28,144,6,[]⟩
def new256 : Digest := ⟨32,136,6,[]⟩
def new384 : Digest := ⟨48,104,6,[]⟩
def new512 : Digest := ⟨64,72,6,[]⟩
def newLegacyKeccak256 : Digest := ⟨32,136,1,[]⟩
def newLegacyKeccak512 : Digest := ⟨64,72,1,[]⟩

-- Go 1.27.0 crypto/internal/fips140/sha3/sha3.go:55–71.
def digestSize (d : Digest) := d.size
def digestBlockSize (d : Digest) := d.rate
def digestReset (d : Digest) : Digest := { d with input := [] }
def digestClone (d : Digest) : Digest × Bool := (d, true)

-- Go 1.27.0 crypto/sha3/sha3.go:112–129.
def publicNew224 := new224
def publicNew256 := new256
def publicNew384 := new384
def publicNew512 := new512

/-- Go 1.27.0 crypto/sha3/sha3.go:131–135.
The input snapshot is restricted to absorbing states before permutation. -/
def publicInit (d : Digest) : Digest := if digestSize d == 0 then publicNew256 else d

-- Go 1.27.0 crypto/sha3/sha3.go:150–165.
def publicReset (d : Digest) := digestReset (publicInit d)
def publicSize (d : Digest) := (digestSize (publicInit d), publicInit d)
def publicBlockSize (d : Digest) := (digestBlockSize (publicInit d), publicInit d)

/-- Go 1.27.0 crypto/sha3/sha3.go:105–109.
The handle records whether the returned pointer is the embedded field. -/
def publicUnwrap (d : Option Digest) : Except String (Digest × Bool) :=
  match d with
  | none => .error "nil"
  | some d => .ok (publicInit d, true)

/-- Go 1.27.0 crypto/internal/fips140hash/hash.go:14–15 delegates
to the linker target in crypto/sha3/sha3.go. -/
def linkedUnwrap := publicUnwrap

inductive Hash where
  | nilInterface
  | sha3 (digest : Option Digest)
  | other (identity : Nat)
  deriving DecidableEq

inductive HashResult where
  | nilInterface
  | digest (d : Digest) (embedded : Bool)
  | other (identity : Nat)
  deriving DecidableEq

/-- Go 1.27.0 crypto/internal/fips140hash/hash.go:23–28. -/
def unwrap : Hash → Except String HashResult
  | .nilInterface => .ok .nilInterface
  | .sha3 d => (linkedUnwrap d).map fun (digest, embedded) => .digest digest embedded
  | .other identity => .ok (.other identity)

/-- Go 1.27.0 crypto/internal/fips140hash/hash.go:32–34.
The callback thunk is applied at each invocation of the adapter. -/
def unwrapNew (constructor : Unit → Except String Hash) : Unit → Except String HashResult :=
  fun () => (constructor ()).bind unwrap

theorem new224_rate : new224.rate = 144 := rfl
theorem new256_rate : new256.rate = 136 := rfl
theorem new384_rate : new384.rate = 104 := rfl
theorem new512_rate : new512.rate = 72 := rfl
theorem newLegacyKeccak256_separator : newLegacyKeccak256.separator = 1 := rfl
theorem newLegacyKeccak512_separator : newLegacyKeccak512.separator = 1 := rfl

theorem digestSize_field (d : Digest) : digestSize d = d.size := rfl
theorem digestBlockSize_field (d : Digest) : digestBlockSize d = d.rate := rfl
theorem digestReset_clear (d : Digest) : (digestReset d).input = [] := rfl
theorem digestClone_equal (d : Digest) : (digestClone d).1 = d := rfl

theorem publicNew224_size : publicNew224.size = 28 := rfl
theorem publicNew256_size : publicNew256.size = 32 := rfl
theorem publicNew384_size : publicNew384.size = 48 := rfl
theorem publicNew512_size : publicNew512.size = 64 := rfl

theorem publicInit_zero : publicInit {} = publicNew256 := rfl
theorem publicReset_clear (d : Digest) : (publicReset d).input = [] := rfl
theorem publicSize_zero : (publicSize {}).1 = 32 := rfl
theorem publicBlockSize_zero : (publicBlockSize {}).1 = 136 := rfl
theorem publicUnwrap_nil : publicUnwrap none = .error "nil" := rfl
theorem linkedUnwrap_nil : linkedUnwrap none = .error "nil" := rfl
theorem unwrap_other (id : Nat) : unwrap (.other id) = .ok (.other id) := rfl

theorem unwrapNew_failed (constructor : Unit → Except String Hash) (message : String)
    (h : constructor () = .error message) : unwrapNew constructor () = .error message := by
  simp [unwrapNew, h, Except.bind]

end GoLean.Crypto.Internal.SHA3Metadata
