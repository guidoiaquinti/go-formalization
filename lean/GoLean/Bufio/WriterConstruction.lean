import Init

namespace GoLean.Bufio

structure WriterState where
  size : Nat
  buffered : Nat
  deriving DecidableEq

inductive WriterInput where
  | ordinary
  | buffered (state : WriterState)
  | nilBuffered

inductive WriterOutcome where
  | nilReceiver
  | writer (reused : Bool) (state : WriterState)

/-- Go 1.27.0 src/bufio/bufio.go:589–602.
Reuse checks the original request before applying the default size for nonpositive requests.
The successful allocation model observes size and buffered byte count. -/
def newWriterSize (input : WriterInput) (request : Int) : WriterOutcome :=
  let fresh := .writer false ⟨if request ≤ 0 then 4096 else request.toNat, 0⟩
  match input with
  | .ordinary => fresh
  | .nilBuffered => .nilReceiver
  | .buffered state =>
    if request ≤ (state.size : Int) then .writer true state else fresh

theorem newWriterSize_reuses (state : WriterState) (request : Int)
    (adequate : request ≤ (state.size : Int)) :
    newWriterSize (.buffered state) request = .writer true state := by
  simp [newWriterSize, adequate]

/-- Go 1.27.0 src/bufio/bufio.go:18–20,604–609. Use the same constructor
and reuse rules with the default buffer size. -/
def newWriter (input : WriterInput) : WriterOutcome := newWriterSize input 4096

theorem newWriter_default (input : WriterInput) :
    newWriter input = newWriterSize input 4096 := rfl

/-- Go 1.27.0 src/bufio/bufio.go:611–612. The size is the underlying buffer
length. A missing receiver models a nil pointer dereference. -/
def writerSize (receiver : Option WriterState) : Option Nat := receiver.map WriterState.size

theorem writerSize_independentOfBuffered (size first second : Nat) :
    writerSize (some ⟨size, first⟩) = writerSize (some ⟨size, second⟩) := rfl

structure ReadWriterRefs where
  readerRef : Option Nat
  writerRef : Option Nat
  deriving DecidableEq

/-- Go 1.27.0 src/bufio/bufio.go:840–842. Each token identifies an
embedded pointer, with none representing nil. The aggregate is freshly allocated. -/
def newReadWriter (reader writer : Option Nat) : ReadWriterRefs := ⟨reader, writer⟩

theorem newReadWriter_embeds (reader writer : Option Nat) :
    (newReadWriter reader writer).readerRef = reader ∧
    (newReadWriter reader writer).writerRef = writer := ⟨rfl, rfl⟩

end GoLean.Bufio
