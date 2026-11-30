namespace GoLean.Archive.Zip

/-- The package registry contains values stored at the Decompressor type.
    Loading distinguishes a missing key from a present typed nil function. -/
def packageDecompressor (method : BitVec 16)
    (load : BitVec 16 → Option (Option Nat)) : Option Nat :=
  match load method with
  | none => none
  | some callback => callback

theorem packageDecompressor_missing (method : BitVec 16)
    (load : BitVec 16 → Option (Option Nat)) (missing : load method = none) :
    packageDecompressor method load = none := by
  simp [packageDecompressor, missing]

theorem packageDecompressor_registered (method : BitVec 16) (callback : Option Nat)
    (load : BitVec 16 → Option (Option Nat)) (present : load method = some callback) :
    packageDecompressor method load = callback := by
  simp [packageDecompressor, present]

/-- Callback identity is represented by a tag. A present key can hold a nil
    function. A nil local function follows the same fallback as a missing key. -/
def readerDecompressor (method : BitVec 16)
    (localLookup : BitVec 16 → Option (Option Nat))
    (globalLookup : BitVec 16 → Option Nat) : Option Nat :=
  match (localLookup method).join with
  | some callback => some callback
  | none => globalLookup method

theorem readerDecompressor_local (method : BitVec 16) (callback : Nat)
    (localLookup : BitVec 16 → Option (Option Nat)) (globalLookup : BitVec 16 → Option Nat)
    (present : localLookup method = some (some callback)) :
    readerDecompressor method localLookup globalLookup = some callback := by
  simp [readerDecompressor, present]

theorem readerDecompressor_nil (method : BitVec 16)
    (localLookup : BitVec 16 → Option (Option Nat)) (globalLookup : BitVec 16 → Option Nat)
    (nilCallback : localLookup method = some none) :
    readerDecompressor method localLookup globalLookup = globalLookup method := by
  simp [readerDecompressor, nilCallback]

theorem readerDecompressor_missing (method : BitVec 16)
    (localLookup : BitVec 16 → Option (Option Nat)) (globalLookup : BitVec 16 → Option Nat)
    (missing : localLookup method = none) :
    readerDecompressor method localLookup globalLookup = globalLookup method := by
  simp [readerDecompressor, missing]

end GoLean.Archive.Zip
