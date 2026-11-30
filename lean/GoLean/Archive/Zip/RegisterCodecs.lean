namespace GoLean.Archive.Zip

/-- An absent method is distinct from a present typed nil callback.
    Positive natural numbers denote concrete callback identities. -/
abbrev CodecTable := BitVec 16 → Option (Option Nat)

structure CodecRegistration where
  table : CodecTable
  panicMessage : Option String

private def registerCodec (duplicate : String) (table : CodecTable) (method : BitVec 16)
    (callback : Option Nat) : CodecRegistration :=
  match table method with
  | none => ⟨fun key => if key = method then some callback else table key, none⟩
  | some _ => ⟨table, some duplicate⟩

def registerCompressor (table : CodecTable) (method : BitVec 16) (callback : Option Nat) :
    CodecRegistration :=
  registerCodec "compressor already registered" table method callback

def registerDecompressor (table : CodecTable) (method : BitVec 16) (callback : Option Nat) :
    CodecRegistration :=
  registerCodec "decompressor already registered" table method callback

theorem registerCompressor_insert (table : CodecTable) (method : BitVec 16) (callback : Option Nat)
    (absent : table method = none) :
    (registerCompressor table method callback).table method = some callback ∧
    (registerCompressor table method callback).panicMessage = none := by
  simp [registerCompressor, registerCodec, absent]

theorem registerCompressor_duplicate (table : CodecTable) (method : BitVec 16)
    (callback prior : Option Nat) (present : table method = some prior) :
    (registerCompressor table method callback).table = table ∧
    (registerCompressor table method callback).panicMessage = some "compressor already registered" := by
  simp [registerCompressor, registerCodec, present]

theorem registerCompressor_untouched (table : CodecTable) (method peer : BitVec 16)
    (callback : Option Nat) (different : peer ≠ method) :
    (registerCompressor table method callback).table peer = table peer := by
  unfold registerCompressor registerCodec
  split <;> simp [different]

theorem registerDecompressor_insert (table : CodecTable) (method : BitVec 16) (callback : Option Nat)
    (absent : table method = none) :
    (registerDecompressor table method callback).table method = some callback ∧
    (registerDecompressor table method callback).panicMessage = none := by
  simp [registerDecompressor, registerCodec, absent]

theorem registerDecompressor_duplicate (table : CodecTable) (method : BitVec 16)
    (callback prior : Option Nat) (present : table method = some prior) :
    (registerDecompressor table method callback).table = table ∧
    (registerDecompressor table method callback).panicMessage = some "decompressor already registered" := by
  simp [registerDecompressor, registerCodec, present]

theorem registerDecompressor_untouched (table : CodecTable) (method peer : BitVec 16)
    (callback : Option Nat) (different : peer ≠ method) :
    (registerDecompressor table method callback).table peer = table peer := by
  unfold registerDecompressor registerCodec
  split <;> simp [different]

end GoLean.Archive.Zip
