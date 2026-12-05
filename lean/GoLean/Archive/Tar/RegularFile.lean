import GoLean.Archive.Tar.RegularTransfer

namespace GoLean.Archive.Tar

structure RegularFileStep where
  count : Nat
  remaining : Nat
  reply : String
  called : Bool
  deriving DecidableEq

/-- Go 1.27.0, archive/tar/reader.go:698–714. Source mode 0 returns a
bounded prefix and EOF, mode 1 returns the prefix and a sentinel error,
and mode 2 returns a bounded prefix without an error. -/
def regFileReaderRead (remaining requested available sourceMode : Nat) : RegularFileStep :=
  let want := min remaining requested
  let count := min want available
  let rest := remaining - count
  let called := want != 0
  let reply := if called && sourceMode == 1 then "source"
    else if called && sourceMode == 0 then if rest == 0 then "eof" else "unexpected-eof"
    else if rest == 0 then "eof" else "ok"
  ⟨count, rest, reply, called⟩

/-- Go 1.27.0, archive/tar/writer.go:540–557. -/
def regFileWriterWrite (remaining requested capacity : Nat) (sinkError : Bool) : RegularFileStep :=
  let want := min remaining requested
  let called := want != 0
  let failed := called && sinkError
  let count := if failed then min want capacity else want
  ⟨count, remaining - count,
    if failed then "sink" else if requested > remaining then "too-long" else "ok", called⟩

structure RegularFileCopy where
  count : Nat
  consumed : Nat
  remaining : Nat
  reply : String
  fastCalls : Nat
  deriving DecidableEq

private def copyResult (r : TransferResult) : RegularFileCopy :=
  ⟨r.count, r.consumed, r.remaining, r.reply, r.fastCalls⟩

/-- Go 1.27.0, archive/tar/reader.go:716–718, with bounded one-read callbacks. -/
def regFileReaderWriteTo (f : RegularTransfer) : RegularFileCopy :=
  copyResult (readerWriteTo { f with sticky := false })

/-- Go 1.27.0, archive/tar/writer.go:559–561, with bounded one-read callbacks. -/
def regFileWriterReadFrom (f : RegularTransfer) : RegularFileCopy :=
  copyResult (writerReadFrom { f with sticky := false })

/-- Go 1.27.0, archive/tar/reader.go:721–723, current stored int64. -/
def regFileReaderLogicalRemaining (remaining : Int) : Int := remaining
/-- Go 1.27.0, archive/tar/reader.go:726–728, current stored int64. -/
def regFileReaderPhysicalRemaining (remaining : Int) : Int := remaining
/-- Go 1.27.0, archive/tar/writer.go:564–566, current stored int64. -/
def regFileWriterLogicalRemaining (remaining : Int) : Int := remaining
/-- Go 1.27.0, archive/tar/writer.go:569–571, current stored int64. -/
def regFileWriterPhysicalRemaining (remaining : Int) : Int := remaining

theorem regFileReaderRead_empty (n input mode : Nat) :
    regFileReaderRead 0 n input mode = ⟨0, 0, "eof", false⟩ := rfl
theorem regFileWriterWrite_empty (n capacity : Nat) (failed : Bool) :
    regFileWriterWrite n 0 capacity failed = ⟨0, n, "ok", false⟩ := by
  simp [regFileWriterWrite]
theorem regFileReaderWriteTo_empty : regFileReaderWriteTo ⟨0, 0, 0, false, false, false, false⟩ =
    ⟨0, 0, 0, "ok", 0⟩ := rfl
theorem regFileWriterReadFrom_empty : regFileWriterReadFrom ⟨0, 0, 0, false, false, false, false⟩ =
    ⟨0, 0, 0, "ok", 0⟩ := rfl

theorem regFileReaderLogicalRemaining_exact (n : Int) : regFileReaderLogicalRemaining n = n := rfl
theorem regFileReaderPhysicalRemaining_exact (n : Int) : regFileReaderPhysicalRemaining n = n := rfl
theorem regFileWriterLogicalRemaining_exact (n : Int) : regFileWriterLogicalRemaining n = n := rfl
theorem regFileWriterPhysicalRemaining_exact (n : Int) : regFileWriterPhysicalRemaining n = n := rfl

end GoLean.Archive.Tar
