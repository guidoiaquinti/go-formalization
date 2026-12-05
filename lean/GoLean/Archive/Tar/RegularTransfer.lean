namespace GoLean.Archive.Tar

/-- Bounded regular entry copy profiles. The source returns its available
prefix in one read. A following read returns EOF. The sink either accepts
the whole request or accepts a bounded prefix and returns an error. -/
structure RegularTransfer where
  remaining : Nat
  available : Nat
  capacity : Nat
  sourceError : Bool
  sinkError : Bool
  fast : Bool
  sticky : Bool

structure TransferResult where
  count : Nat
  consumed : Nat
  remaining : Nat
  reply : String
  sticky : String
  fastCalls : Nat
  deriving DecidableEq

private def copyWrite (f : RegularTransfer) (attempt : Nat) : Nat × String :=
  if attempt = 0 then (0, "ok")
  else if f.sinkError then (min attempt f.capacity, "sink")
  else (attempt, "ok")

/-- Go 1.27.0, src/archive/tar/reader.go:681–709, regular-file branch;
io.Copy invokes destination ReaderFrom when the destination supplies it. -/
def readerWriteTo (f : RegularTransfer) : TransferResult :=
  if f.sticky then ⟨0, 0, f.remaining, "prior", "prior", 0⟩ else
    let read := min f.remaining f.available
    let (written, sinkReply) := copyWrite f read
    let reply := if sinkReply ≠ "ok" then sinkReply
      else if f.remaining > 0 && f.sourceError then "source"
      else if read < f.remaining then "unexpected-eof"
      else "ok"
    ⟨written, read, f.remaining - read, reply, reply, if f.fast then 1 else 0⟩

/-- Go 1.27.0, src/archive/tar/writer.go:501–510 and 534–558,
regular-file branch. io.Copy invokes source WriterTo when available. -/
def writerReadFrom (f : RegularTransfer) : TransferResult :=
  if f.sticky then ⟨0, 0, f.remaining, "prior", "prior", 0⟩ else
    let (written, sinkReply) := copyWrite f (min f.remaining f.available)
    let reply := if sinkReply ≠ "ok" then sinkReply
      else if f.available > f.remaining then "too-long"
      else if f.sourceError then "source"
      else "ok"
    ⟨written, f.available, f.remaining - written, reply,
      if reply = "too-long" then "ok" else reply, if f.fast then 1 else 0⟩

theorem readerWriteTo_sticky (f : RegularTransfer) :
    readerWriteTo { f with sticky := true } = ⟨0, 0, f.remaining, "prior", "prior", 0⟩ := rfl

theorem writerReadFrom_sticky (f : RegularTransfer) :
    writerReadFrom { f with sticky := true } = ⟨0, 0, f.remaining, "prior", "prior", 0⟩ := rfl

end GoLean.Archive.Tar
