import GoLean.Archive.Zip.RegisterCodecs

namespace GoLean.Archive.Zip

private def setLocal (table : Option CodecTable) (method : BitVec 16)
    (callback : Option Nat) : CodecTable :=
  fun key => if key = method then some callback else (table.bind fun entries => entries key)

/-- Go 1.27.0 src/archive/zip/reader.go:182–187. The outer option represents
    the reader pointer. The inner option represents allocation of its map. -/
def readerRegisterDecompressor (reader : Option (Option CodecTable)) (method : BitVec 16)
    (callback : Option Nat) : Option CodecTable :=
  reader.map fun table => setLocal table method callback

/-- Go 1.27.0 src/archive/zip/writer.go:553–558. -/
def writerRegisterCompressor (writer : Option (Option CodecTable)) (method : BitVec 16)
    (callback : Option Nat) : Option CodecTable :=
  writer.map fun table => setLocal table method callback

inductive RegistryCell where
  | absent
  | typed (callback : Option Nat)
  | wrongType

inductive CompressorResult where
  | found (callback : Option Nat)
  | nilReceiver
  | typeAssertion

/-- Go 1.27.0 src/archive/zip/register.go:133–139. -/
def lookupCompressor (registry : BitVec 16 → RegistryCell) (method : BitVec 16) :
    CompressorResult :=
  match registry method with
  | .absent => .found none
  | .typed callback => .found callback
  | .wrongType => .typeAssertion

/-- Go 1.27.0 src/archive/zip/writer.go:604–610. A nil local callback,
    regardless of key presence, triggers the package-level lookup. -/
def writerCompressor (writer : Option (Option CodecTable))
    (registry : BitVec 16 → RegistryCell) (method : BitVec 16) : CompressorResult :=
  match writer with
  | none => .nilReceiver
  | some table =>
    match (table.bind fun values => (values method).join) with
    | some id => .found (some id)
    | none => lookupCompressor registry method

theorem readerRegisterDecompressor_overwrites (table : Option CodecTable)
    (method : BitVec 16) (callback : Option Nat) :
    (readerRegisterDecompressor (some table) method callback).bind (· method) =
      some callback := by simp [readerRegisterDecompressor, setLocal]

theorem writerRegisterCompressor_retainsOther (table : Option CodecTable)
    (method other : BitVec 16) (callback : Option Nat) (different : other ≠ method) :
    (writerRegisterCompressor (some table) method callback).bind (· other) =
      table.bind (· other) := by simp [writerRegisterCompressor, setLocal, different]

theorem lookupCompressor_typedNil (method : BitVec 16) :
    lookupCompressor (fun _ => .typed none) method = .found none := rfl

theorem writerCompressor_nilFallback (registry : BitVec 16 → RegistryCell) (method : BitVec 16) :
    writerCompressor (some (some (fun _ => some none))) registry method =
      lookupCompressor registry method := rfl

end GoLean.Archive.Zip
