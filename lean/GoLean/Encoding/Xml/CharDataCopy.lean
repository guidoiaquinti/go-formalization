import GoLean.Bytes.CopyReplace

namespace GoLean.Encoding.Xml

abbrev Data := Option (List Nat)

/-- Separate slice views for the original and the copy. A write models
    an in-bounds byte update to one view. -/
structure CopyState where
  original : Data
  copied : Data

def writeOriginal (state : CopyState) (index value : Nat) : CopyState :=
  { state with original := state.original.map (fun data => data.set index value) }

def writeCopy (state : CopyState) (index value : Nat) : CopyState :=
  { state with copied := state.copied.map (fun data => data.set index value) }

/-- Go 1.27.0 src/encoding/xml/xml.go:79–84 delegates to bytes.Clone.
    The nil branch returns nil and append to an empty destination
    gives populated inputs independent storage (src/bytes/bytes.go:1391–1396).
    The state projects that separation to the byte contents of each view. -/
def charDataCopy (input : Data) : CopyState :=
  ⟨input, (GoLean.Bytes.cloneBytes input).bytes⟩

theorem charDataCopy_contents (input : Data) :
    (charDataCopy input).original = input ∧ (charDataCopy input).copied = input :=
  ⟨rfl, GoLean.Bytes.cloneBytes_contents input⟩

theorem charDataCopy_writes (input : Data) (a b x y : Nat) :
    let state := charDataCopy input
    (writeOriginal state a x).copied = input ∧
    (writeCopy state b y).original = input ∧
    (writeCopy (writeOriginal state a x) b y).original =
      input.map (fun data => data.set a x) ∧
    (writeCopy (writeOriginal state a x) b y).copied =
      input.map (fun data => data.set b y) := by
  simp [writeOriginal, writeCopy, charDataCopy, GoLean.Bytes.cloneBytes_contents]

end GoLean.Encoding.Xml
