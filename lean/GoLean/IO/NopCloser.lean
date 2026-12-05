namespace GoLean.IO

inductive NopCloserState (α : Type) where
  | plain (reader : α)
  | writerTo (reader : α)

/-- Go 1.27.0 io/io.go:682–687. The interface test determines
the wrapper type and retains the original reader in either branch. -/
def nopCloser (reader : α) (hasWriterTo : Bool) : NopCloserState α :=
  if hasWriterTo then .writerTo reader else .plain reader

theorem nopCloser_plain (reader : α) : nopCloser reader false = .plain reader := rfl
theorem nopCloser_writerTo (reader : α) : nopCloser reader true = .writerTo reader := rfl

/-- Go 1.27.0 io/io.go:693. Closing the plain wrapper returns nil and
leaves the supplied reader state intact. -/
def nopCloserClose (readerState : α) : Option Unit × α :=
  (none, readerState)

theorem nopCloserClose_noEffect (readerState : α) :
    nopCloserClose readerState = (none, readerState) := rfl

/-- Go 1.27.0 io/io.go:699. Closing the transfer-capable wrapper has
the same no-op behavior as closing the plain wrapper. -/
def nopCloserWriterToClose (readerState : α) : Option Unit × α :=
  nopCloserClose readerState

theorem nopCloserWriterToClose_noEffect (readerState : α) :
    nopCloserWriterToClose readerState = (none, readerState) := rfl

end GoLean.IO

namespace GoLean.IO

/-- Go 1.27.0 io/io.go:701–703. The absent delegate represents a failed
WriterTo assertion on a wrapper constructed outside NopCloser. -/
def nopCloserWriterToWriteTo {α β : Type} (writer : α) (delegate : Option (α → β)) : Except Unit β :=
  match delegate with
  | none => .error ()
  | some transfer => .ok (transfer writer)

theorem nopCloserWriterToWriteTo_forwards (writer : α) (transfer : α → β) :
    nopCloserWriterToWriteTo writer (some transfer) = .ok (transfer writer) := rfl

theorem nopCloserWriterToWriteTo_badWrapper {α β : Type} (writer : α) :
    nopCloserWriterToWriteTo (β := β) writer none = .error () := rfl

end GoLean.IO
