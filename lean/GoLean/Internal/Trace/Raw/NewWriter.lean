import GoLean.Internal.Trace.Version

namespace GoLean.Internal.Trace.Raw

open GoLean.Internal.Trace.Version (writeHeader)

/-- Go 1.27.0, src/internal/trace/raw/writer.go:30–33.
The callback represents the writer retained by the returned state. -/
def newWriter (v : BitVec 32) (write : String → Nat × Bool)
    (specs : BitVec 32 → Option Nat) : (BitVec 32 × Option Nat × Nat) × Bool :=
  let (_, failed) := writeHeader v write
  ((v, specs v, 0), failed)

theorem newWriter_spec (v : BitVec 32) (write : String → Nat × Bool)
    (specs : BitVec 32 → Option Nat) :
    newWriter v write specs =
      ((v, specs v, 0),
        (write ("go 1." ++ toString v.toNat ++ " trace" ++
          String.ofList [Char.ofNat 0, Char.ofNat 0, Char.ofNat 0])).2) := rfl

end GoLean.Internal.Trace.Raw
