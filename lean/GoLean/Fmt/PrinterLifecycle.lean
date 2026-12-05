import GoLean.Fmt.Reset

namespace GoLean.Fmt

structure PrinterLifecycle where
  reordered : Bool
  goodArgNum : Bool
  panicking : Bool
  erroring : Bool
  wrapErrs : Bool
  formatter : ResetState
  bufferLength : Nat
  bufferCapacity : Nat
  bufferNil : Bool
  wrappedLength : Nat
  wrappedCapacity : Nat
  wrappedNil : Bool

/-- Go 1.27.0 fmt/print.go:145–153. Buffer identity 1 means the printer's buffer. -/
def newPrinter (cached : PrinterLifecycle) : PrinterLifecycle :=
  { cached with
    panicking := false
    erroring := false
    wrapErrs := false
    formatter := init cached.formatter 1 }

/-- Go 1.27.0 fmt/print.go:155–175. Models the state before pool reuse. -/
def freePrinter (state : PrinterLifecycle) : PrinterLifecycle :=
  { state with
    bufferLength := 0
    bufferCapacity := if state.bufferCapacity > 65536 then 0 else state.bufferCapacity
    bufferNil := state.bufferNil || state.bufferCapacity > 65536
    wrappedLength := 0
    wrappedCapacity := if state.wrappedCapacity > 8 then 0 else state.wrappedCapacity
    wrappedNil := state.wrappedNil || state.wrappedCapacity > 8 }

theorem newPrinter_rebinds (cached : PrinterLifecycle) :
    (newPrinter cached).formatter.buffer = 1 ∧
    (newPrinter cached).formatter.flags = 0 := ⟨rfl, rfl⟩

theorem freePrinter_lengths (state : PrinterLifecycle) :
    (freePrinter state).bufferLength = 0 ∧ (freePrinter state).wrappedLength = 0 :=
  ⟨rfl, rfl⟩

end GoLean.Fmt
