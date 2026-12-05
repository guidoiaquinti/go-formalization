import GoLean.Internal.Trace.ReadHeader

namespace GoLean.Internal.Trace.Raw

open GoLean.Internal.Trace.Version (readHeader)

/-- Go 1.27.0, src/internal/trace/raw/reader.go:26–33.
The reader token represents the buffered stream after the header scan.
The spec token represents the result of the version table lookup. -/
def newReader (input : List Nat) (buffered : Nat) (specs : BitVec 32 → Option Nat) :
    Option (Nat × BitVec 32 × Option Nat) × Nat :=
  let (version, code) := readHeader input
  if code == 0 then (some (buffered, version, specs version), 0) else (none, code)

theorem newReader_spec (input : List Nat) (buffered : Nat) (specs : BitVec 32 → Option Nat) :
    newReader input buffered specs =
      (if (readHeader input).2 = 0 then
        some (buffered, (readHeader input).1, specs (readHeader input).1)
       else none, (readHeader input).2) := by
  by_cases success : (readHeader input).2 = 0 <;> simp [newReader, success]

end GoLean.Internal.Trace.Raw
