namespace GoLean.Crypto.HashRegistry

private def labels : List String :=
  ["", "MD4", "MD5", "SHA-1", "SHA-224", "SHA-256", "SHA-384", "SHA-512",
   "MD5+SHA1", "RIPEMD-160", "SHA3-224", "SHA3-256", "SHA3-384", "SHA3-512",
   "SHA-512/224", "SHA-512/256", "BLAKE2s-256", "BLAKE2b-256", "BLAKE2b-384",
   "BLAKE2b-512", "ML-DSA μ message representative"]

/-- Go 1.27.0 crypto/crypto.go:23–68. The default casts uint to native int. -/
def hashString (hash : BitVec width) : String :=
  if 0 < hash.toNat ∧ hash.toNat < 21 then labels[hash.toNat]?.getD ""
  else "unknown hash value " ++ toString hash.toInt

inductive Constructor where
  | token
  | nilResult
  | raises
  deriving DecidableEq

inductive NewResult where
  | token
  | nilResult
  | raises
  | unavailable (message : String)
  deriving DecidableEq

/-- The selected registry entry, projected to an unregistered state or
the behavior of its stored Go callback. Go 1.27.0 crypto/crypto.go:149–151. -/
def available (hash : BitVec width) (entry : Option Constructor) : Bool :=
  hash.toNat < 21 && entry.isSome

/-- Go 1.27.0 crypto/crypto.go:138–145. The second component says whether
the constructor was called. A constructor's panic is propagated. -/
def newHash (hash : BitVec width) (entry : Option Constructor) : NewResult × Bool :=
  let failure := (.unavailable ("crypto: requested hash function unavailable: " ++ hashString hash), false)
  if 0 < hash.toNat ∧ hash.toNat < 21 then
    match entry with
    | none => failure
    | some .token => (.token, true)
    | some .nilResult => (.nilResult, true)
    | some .raises => (.raises, true)
  else failure

/-- Go 1.27.0 crypto/crypto.go:156–164. Failure preserves the selected entry. -/
def registerHash (hash : BitVec width) (before candidate : Option Constructor) :
    Option Constructor × Option String :=
  if hash.toNat == 0 || hash.toNat >= 21 then
    (before, some "crypto: RegisterHash of unknown hash function")
  else if hash.toNat == 20 then
    (before, some "crypto: cannot RegisterHash for MLDSAMu")
  else (candidate, none)

theorem hashString_unknown (hash : BitVec width)
    (unknown : hash.toNat = 0 ∨ 21 ≤ hash.toNat) :
    hashString hash = "unknown hash value " ++ toString hash.toInt := by
  have outside : ¬ (0 < hash.toNat ∧ hash.toNat < 21) := by omega
  simp [hashString, outside]

theorem available_unregistered (hash : BitVec width) : available hash none = false := by
  simp [available]

theorem available_registered (hash : BitVec width) (callback : Constructor) :
    available hash (some callback) = decide (hash.toNat < 21) := by
  simp [available]

theorem newHash_nilResult (hash : BitVec width) (known : 0 < hash.toNat ∧ hash.toNat < 21) :
    newHash hash (some .nilResult) = (.nilResult, true) := by
  simp [newHash, known]

theorem newHash_propagatesPanic (hash : BitVec width)
    (known : 0 < hash.toNat ∧ hash.toNat < 21) :
    newHash hash (some .raises) = (.raises, true) := by
  simp [newHash, known]

theorem registerHash_replace (hash : BitVec width) (before candidate : Option Constructor)
    (legal : 0 < hash.toNat ∧ hash.toNat < 20) :
    registerHash hash before candidate = (candidate, none) := by
  have nonzero : hash.toNat ≠ 0 := by omega
  have inRange : ¬ (21 ≤ hash.toNat) := by omega
  have notReserved : hash.toNat ≠ 20 := by omega
  simp [registerHash, nonzero, inRange, notReserved]

theorem registerHash_reserved (hash : BitVec width) (before candidate : Option Constructor)
    (reserved : hash.toNat = 20) :
    registerHash hash before candidate = (before, some "crypto: cannot RegisterHash for MLDSAMu") := by
  simp [registerHash, reserved]

end GoLean.Crypto.HashRegistry
