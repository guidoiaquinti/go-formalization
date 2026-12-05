import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

structure RegularReader where
  remaining : Nat
  padding : Nat
  sticky : String := "ok"
  calls : Nat := 0

/-- Go 1.27.0 archive/tar/reader.go:39–41. -/
def newReader : RegularReader := ⟨0, 0, "ok", 0⟩

private def headerOnly (flag : Nat) : Bool := [49, 50, 51, 52, 53, 54].contains flag

structure RegularSetup where
  state : RegularReader
  status : String
  replaced : Bool

/-- Go 1.27.0 archive/tar/reader.go:179–191. Header-only entries ignore their
declared size. Rejection preserves the original state. -/
def handleRegularFile (r : RegularReader) (flag : Nat) (size : Int) : RegularSetup :=
  let remaining := if headerOnly flag then 0 else size
  if remaining < 0 then ⟨r, "header", false⟩
  else ⟨{r with remaining := remaining.toNat, padding := (blockPadding remaining).toNat}, "ok", true⟩

structure ReaderScript where
  stopCall : Nat
  acceptedOnError : Nat
  sourceError : String
  seed : Nat

structure ReaderEvent where
  requested : Nat
  accepted : Nat
  byte : Nat

structure ReadOutcome where
  state : RegularReader
  count : Nat
  status : String
  event : Option ReaderEvent

/-- Go 1.27.0 archive/tar/reader.go:660–669, 698–714, for regular file states.
Only non-EOF read errors become persistent. -/
def readerRead (script : ReaderScript) (r : RegularReader) (requested : Nat) : ReadOutcome :=
  if r.sticky != "ok" then ⟨r, 0, r.sticky, none⟩ else
    let allowed := min requested r.remaining
    let called := allowed != 0
    let nextCall := if called then r.calls + 1 else r.calls
    let stops := called && nextCall == script.stopCall
    let accepted := if stops then min script.acceptedOnError allowed else allowed
    let remaining := r.remaining - accepted
    let sourceError := if stops then script.sourceError else "ok"
    let status := if sourceError == "eof" && remaining > 0 then "unexpected"
      else if sourceError == "ok" && remaining == 0 then "eof" else sourceError
    let persistent := if status == "eof" then "ok" else status
    let event := if called then some ⟨allowed, accepted, (nextCall + script.seed) % 251 + 1⟩ else none
    ⟨⟨remaining, r.padding, persistent, nextCall⟩, accepted, status, event⟩

theorem newReader_empty : newReader = ⟨0, 0, "ok", 0⟩ := rfl
theorem handleRegularFile_directory (r : RegularReader) (size : Int) :
    handleRegularFile r 53 size = ⟨{r with remaining := 0, padding := 0}, "ok", true⟩ := rfl
theorem readerRead_sticky (script : ReaderScript) (r : RegularReader) (requested : Nat)
    (sticky : r.sticky ≠ "ok") :
    readerRead script r requested = ⟨r, 0, r.sticky, none⟩ := by
  simp [readerRead, sticky]

end GoLean.Archive.Tar
