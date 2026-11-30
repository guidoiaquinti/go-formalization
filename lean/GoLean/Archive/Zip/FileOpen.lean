import GoLean.Archive.Zip.OpenRaw
import GoLean.Archive.Zip.FileMode
import GoLean.Archive.Zip.ReaderDecompressor

namespace GoLean.Archive.Zip

inductive FileOpenResult where
  | headerError (err : DataOffsetError)
  | directory (nonempty : Bool)
  | algorithmError
  | checksumReader (callback start size : Nat) (descriptor : Option (Nat × Nat))

/-- The initial reader setup, before any payload reads or checksum updates.
    Section ranges are assumed representable as nonnegative signed int64s. -/
def fileOpen (offset compressedSize uncompressedSize : Nat) (header name : List (BitVec 8))
    (readFailed : Bool) (flags method : BitVec 16)
    (localLookup : BitVec 16 → Option (Option Nat)) (globalLookup : BitVec 16 → Option Nat) :
    FileOpenResult :=
  match fileOpenRaw offset compressedSize header readFailed with
  | .error err => .headerError err
  | .ok (start, size) =>
    if name.getLast? = some 47#8 then .directory (uncompressedSize != 0)
    else
      match readerDecompressor method localLookup globalLookup with
      | none => .algorithmError
      | some callback =>
        let descriptor := if fileHeaderHasDataDescriptor flags then some (start + size, 16) else none
        .checksumReader callback start size descriptor

theorem fileOpen_headerError (offset compressed uncompressed : Nat) (header name : List (BitVec 8))
    (readFailed : Bool) (flags method : BitVec 16)
    (localLookup : BitVec 16 → Option (Option Nat)) (globalLookup : BitVec 16 → Option Nat)
    (err : DataOffsetError) (failed : fileOpenRaw offset compressed header readFailed = .error err) :
    fileOpen offset compressed uncompressed header name readFailed flags method localLookup globalLookup =
      .headerError err := by
  simp [fileOpen, failed]

theorem fileOpen_directory (offset compressed uncompressed start : Nat) (header name : List (BitVec 8))
    (flags method : BitVec 16) (localLookup : BitVec 16 → Option (Option Nat))
    (globalLookup : BitVec 16 → Option Nat)
    (found : fileOpenRaw offset compressed header false = .ok (start, compressed))
    (directory : name.getLast? = some 47#8) :
    fileOpen offset compressed uncompressed header name false flags method localLookup globalLookup =
      .directory (uncompressed != 0) := by
  simp [fileOpen, found, directory]

theorem fileOpen_file (offset compressed uncompressed start : Nat) (header name : List (BitVec 8))
    (flags method : BitVec 16) (localLookup : BitVec 16 → Option (Option Nat))
    (globalLookup : BitVec 16 → Option Nat)
    (found : fileOpenRaw offset compressed header false = .ok (start, compressed))
    (regular : name.getLast? ≠ some 47#8) :
    fileOpen offset compressed uncompressed header name false flags method localLookup globalLookup =
      match readerDecompressor method localLookup globalLookup with
      | none => .algorithmError
      | some callback => .checksumReader callback start compressed
          (if fileHeaderHasDataDescriptor flags then some (start + compressed, 16) else none) := by
  simp [fileOpen, found, regular]

end GoLean.Archive.Zip
