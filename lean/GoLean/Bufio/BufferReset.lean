import Init

namespace GoLean.Bufio

structure ReaderBufferState where
  buffer : Option Int
  readIndex : Int
  writeIndex : Int
  source : Int
  hasError : Bool
  lastByte : Int
  lastRuneSize : Int
  deriving DecidableEq

structure WriterBufferState where
  buffer : Option Int
  count : Int
  destination : Int
  hasError : Bool
  deriving DecidableEq

/-- Go 1.27.0 src/bufio/bufio.go:87–94. Overwrite every reader field.
Buffer lengths omit contents, and source tokens identify Go interfaces. -/
def readerResetFields (buffer : Option Int) (source : Int) : ReaderBufferState :=
  ⟨buffer, 0, 0, source, false, -1, -1⟩

theorem readerResetFields_cleared (buffer : Option Int) (source : Int) :
    (readerResetFields buffer source).readIndex = 0 ∧
    (readerResetFields buffer source).writeIndex = 0 ∧
    (readerResetFields buffer source).lastByte = -1 ∧
    (readerResetFields buffer source).lastRuneSize = -1 := by
  simp [readerResetFields]

/-- Go 1.27.0 src/bufio/bufio.go:74–85. The self check precedes the
nil receiver dereference. The nonself branch keeps an initialized buffer. -/
def readerReset (state : Option ReaderBufferState) (self : Bool) (source : Int) :
    Except Unit (Option ReaderBufferState) :=
  if self then .ok state else
    match state with
    | none => .error ()
    | some old => .ok (some (readerResetFields (some (old.buffer.getD 4096)) source))

theorem readerReset_self (state : Option ReaderBufferState) (source : Int) :
    readerReset state true source = .ok state := rfl

/-- Go 1.27.0 src/bufio/bufio.go:619–632. Keep an initialized buffer
and clear count and sticky error, unless the destination is self. -/
def writerReset (state : Option WriterBufferState) (self : Bool) (destination : Int) :
    Except Unit (Option WriterBufferState) :=
  if self then .ok state else
    match state with
    | none => .error ()
    | some old => .ok (some ⟨some (old.buffer.getD 4096), 0, destination, false⟩)

theorem writerReset_self (state : Option WriterBufferState) (destination : Int) :
    writerReset state true destination = .ok state := rfl

/-- Go 1.27.0 src/bufio/bufio.go:336. Indices describe live slice positions. -/
def readerBuffered (state : Option ReaderBufferState) : Option Int :=
  state.map fun s => s.writeIndex - s.readIndex

theorem readerBuffered_empty (state : ReaderBufferState) (equal : state.writeIndex = state.readIndex) :
    readerBuffered (some state) = some 0 := by
  simp [readerBuffered, equal]

/-- Go 1.27.0 src/bufio/bufio.go:670. The count is stored directly. -/
def writerBuffered (state : Option WriterBufferState) : Option Int :=
  state.map WriterBufferState.count

theorem writerBuffered_count (state : WriterBufferState) :
    writerBuffered (some state) = some state.count := rfl

/-- Go 1.27.0 src/bufio/bufio.go:659. The remaining space is the
underlying length less the current count. -/
def writerAvailable (state : Option WriterBufferState) : Option Int :=
  state.map fun s => s.buffer.getD 0 - s.count

theorem writerAvailable_full (state : WriterBufferState) (full : state.buffer.getD 0 = state.count) :
    writerAvailable (some state) = some 0 := by
  simp [writerAvailable, full]

end GoLean.Bufio
