import Init

namespace GoLean.Bufio

structure ReaderState where
  size : Nat
  buffered : Nat
  deriving DecidableEq

inductive ReaderInput where
  | ordinary
  | buffered (state : ReaderState)
  | nilBuffered

inductive ReaderOutcome where
  | nilReceiver
  | reader (reused : Bool) (state : ReaderState)

/-- Go 1.27.0 src/bufio/bufio.go:44–59,87–94.
Reuse checks the original request before applying the minimum allocation.
The successful allocation model observes size and buffered byte count. -/
def newReaderSize (input : ReaderInput) (request : Int) : ReaderOutcome :=
  let fresh := .reader false ⟨max 16 request.toNat, 0⟩
  match input with
  | .ordinary => fresh
  | .nilBuffered => .nilReceiver
  | .buffered state =>
    if request ≤ (state.size : Int) then .reader true state else fresh

theorem newReaderSize_reuses (state : ReaderState) (request : Int)
    (adequate : request ≤ (state.size : Int)) :
    newReaderSize (.buffered state) request = .reader true state := by
  simp [newReaderSize, adequate]

/-- Go 1.27.0 src/bufio/bufio.go:18–20,61–64. Use the same constructor
and reuse rules with the default buffer size. -/
def newReader (input : ReaderInput) : ReaderOutcome := newReaderSize input 4096

theorem newReader_default (input : ReaderInput) :
    newReader input = newReaderSize input 4096 := rfl

/-- Go 1.27.0 src/bufio/bufio.go:66–67. The size is the underlying buffer
length. A missing receiver models a nil pointer dereference. -/
def readerSize (receiver : Option ReaderState) : Option Nat := receiver.map ReaderState.size

theorem readerSize_independentOfBuffered (size first second : Nat) :
    readerSize (some ⟨size, first⟩) = readerSize (some ⟨size, second⟩) := rfl

end GoLean.Bufio
