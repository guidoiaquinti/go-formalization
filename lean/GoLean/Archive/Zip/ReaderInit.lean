import GoLean.Archive.Zip.DirectoryEnd
import GoLean.Path.Filepath.IsLocal

namespace GoLean.Archive.Zip

structure InitEntry where
  name : List Nat
  offset : Int

structure ReaderInitResult where
  err : Nat := 0
  initialized : Bool := false
  nonnilFiles : Bool := false
  base : Int := 0
  comment : List Nat := []
  entries : List InitEntry := []

private def insecure (entry : InitEntry) : Bool :=
  !entry.name.isEmpty && (entry.name.contains 92 ||
    !GoLean.Path.Filepath.isLocalPath .unix (fun _ => false) (entry.name.map (BitVec.ofNat 8)))

/-- Projects the consecutive successful directory-header reads and the
    first terminal read result. Codes 3 and 6 denote format and short reads. -/
def readerInit (read : EndRead) (size : Nat) (compat : Int → Bool)
    (directory : Int → List InitEntry × Nat) (strict : Bool) : ReaderInitResult :=
  match readDirectoryEnd read size compat with
  | .error err => {err}
  | .value footer base =>
    let pos := (BitVec.ofInt 64 base + BitVec.ofNat 64 footer.offset).toInt
    let (entries, terminal) := directory pos
    let entries := entries.map fun e =>
      {e with offset := (BitVec.ofInt 64 (e.offset + base)).toInt}
    let reserve := footer.size < size && footer.records ≤ (size - footer.size) / 30
    let err :=
      if terminal != 3 && terminal != 6 then terminal
      else if entries.length % 65536 != footer.records % 65536 then terminal
      else if strict && entries.any insecure then 7
      else 0
    ⟨err, true, reserve || !entries.isEmpty, base, footer.comment, entries⟩

theorem readerInit_empty (directory : Int → List InitEntry × Nat) (strict : Bool) :
    (readerInit (fun _ _ => ([], 0)) 0 (fun _ => false) directory strict).initialized = false := rfl

end GoLean.Archive.Zip
