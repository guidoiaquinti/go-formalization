import GoLean.Archive.Tar.SparseMetadata

namespace GoLean.Archive.Tar

structure RegularWriter where
  remaining : Nat
  padding : Nat
  sticky : String := "ok"
  calls : Nat := 0

structure SinkScript where
  failCall : Nat
  acceptedOnError : Nat

structure SinkEvent where
  requested : Nat
  accepted : Nat
  byte : Nat

structure WriterOutcome where
  state : RegularWriter
  count : Nat
  status : String
  events : List SinkEvent := []

/-- Go 1.27.0 archive/tar/writer.go:36–38. Fresh writers have no pending file or padding. -/
def newWriter : RegularWriter := ⟨0, 0, "ok", 0⟩

private def send (script : SinkScript) (w : RegularWriter) (n b : Nat) : WriterOutcome :=
  let call := w.calls + 1
  let failed := call == script.failCall
  let count := if failed then min n script.acceptedOnError else n
  ⟨{w with calls := call}, count, if failed then "sink" else "ok", [⟨n, count, b⟩]⟩

/-- Go 1.27.0 archive/tar/writer.go:480–489, 540–557, for regular files. -/
def writerWrite (script : SinkScript) (w : RegularWriter) (n b : Nat) : WriterOutcome :=
  if w.sticky != "ok" then ⟨w, 0, w.sticky, []⟩ else
    let allowed := min n w.remaining
    let outcome := if allowed == 0 then ⟨w, 0, "ok", []⟩ else send script w allowed b
    let next := {outcome.state with remaining := w.remaining - outcome.count, sticky := outcome.status}
    let status := if outcome.status != "ok" then outcome.status
      else if n > w.remaining then "long" else "ok"
    {outcome with state := next, status := status}

/-- Go 1.27.0 archive/tar/writer.go:52–64. Incomplete files give a nonpersistent error.
A zero-length pad still calls the sink. -/
def writerFlush (script : SinkScript) (w : RegularWriter) : WriterOutcome :=
  if w.sticky != "ok" then ⟨w, 0, w.sticky, []⟩
  else if w.remaining > 0 then ⟨w, 0, s!"missed{w.remaining}", []⟩
  else
    let flushed := send script w w.padding 0
    ⟨{flushed.state with sticky := flushed.status, padding := if flushed.status == "ok" then 0 else w.padding}, 0, flushed.status, flushed.events⟩

/-- Go 1.27.0 archive/tar/writer.go:515–532. A clean entry into Close locks the
writer even when flushing or writing the trailer stops with an error. -/
def writerClose (script : SinkScript) (w : RegularWriter) : WriterOutcome :=
  if w.sticky == "closed" then ⟨w, 0, "ok", []⟩
  else if w.sticky != "ok" then ⟨w, 0, w.sticky, []⟩
  else
    let flushed := writerFlush script w
    let addFooter := fun outcome =>
      if outcome.status != "ok" then outcome else
        let sent := send script outcome.state 512 0
        ⟨sent.state, 0, sent.status, outcome.events ++ sent.events⟩
    let result := addFooter (addFooter flushed)
    {result with state := {result.state with sticky := "closed"}}

theorem newWriter_empty : newWriter = ⟨0, 0, "ok", 0⟩ := rfl
theorem writerWrite_closed (script : SinkScript) (w : RegularWriter) (n b : Nat) :
    writerWrite script {w with sticky := "closed"} n b =
      ⟨{w with sticky := "closed"}, 0, "closed", []⟩ := rfl
theorem writerFlush_incomplete (script : SinkScript) (w : RegularWriter) (pending : w.remaining > 0) :
    writerFlush script {w with sticky := "ok"} =
      ⟨{w with sticky := "ok"}, 0, s!"missed{w.remaining}", []⟩ := by
  simp [writerFlush, pending]
theorem writerClose_idempotent (script : SinkScript) (w : RegularWriter) :
    writerClose script {w with sticky := "closed"} =
      ⟨{w with sticky := "closed"}, 0, "ok", []⟩ := rfl

end GoLean.Archive.Tar
