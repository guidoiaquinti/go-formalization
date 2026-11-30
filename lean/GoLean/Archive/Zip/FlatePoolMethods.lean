namespace GoLean.Archive.Zip

/-- Error 1 denotes the closed-handle error. For a live handle the
    delegate receipt carries its count and error, and the handle stays live. -/
def pooledFlateRead (live : Bool) (count error : Nat) : Nat × Nat × Bool :=
  if live then (count, error, true) else (0, 1, false)

def pooledFlateWrite := pooledFlateRead

/-- Observe the returned error, retained handle and delegated Close call.
    Go returns the handle to its pool before clearing it. -/
def pooledFlateReaderClose (live : Bool) (error : Nat) : Nat × Bool × Bool :=
  if live then (error, false, true) else (0, false, false)

def pooledFlateWriterClose := pooledFlateReaderClose

theorem pooledFlateRead_closed (count error : Nat) :
    pooledFlateRead false count error = (0, 1, false) := rfl

theorem pooledFlateWrite_closed (count error : Nat) :
    pooledFlateWrite false count error = (0, 1, false) := rfl

theorem pooledFlateReaderClose_clears (error : Nat) :
    pooledFlateReaderClose true error = (error, false, true) := rfl

theorem pooledFlateWriterClose_clears (error : Nat) :
    pooledFlateWriterClose true error = (error, false, true) := rfl

end GoLean.Archive.Zip
