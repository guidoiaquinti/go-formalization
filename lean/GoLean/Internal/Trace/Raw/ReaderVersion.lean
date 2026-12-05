namespace GoLean.Internal.Trace.Raw

structure ReaderState where
  version : UInt32

-- Go 1.27.0, src/internal/trace/raw/reader.go:36–38.
def readerVersion (r : ReaderState) : UInt32 := r.version

theorem readerVersion_spec (v : UInt32) : readerVersion ⟨v⟩ = v := rfl

structure TextReaderState where
  version : UInt32

-- Go 1.27.0, src/internal/trace/raw/textreader.go:63–65.
def textReaderVersion (r : TextReaderState) : UInt32 := r.version

theorem textReaderVersion_spec (v : UInt32) : textReaderVersion ⟨v⟩ = v := rfl

end GoLean.Internal.Trace.Raw
