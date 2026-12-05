import GoLean.Internal.Trace.Traceviewer.LinkedWindow
import GoLean.Strconv.ParseIntegers

namespace GoLean.Internal.Trace.Traceviewer

inductive MMUDetailsResponse where
  | dataError
  | invalidWindow
  | links (items : Option (List (UtilWindow × List Nat)))

/-- Go 1.27.0, src/internal/trace/traceviewer/mmu.go:372–397.
Curve lookup is an input. The supplied Examples operation receives the signed
duration and the example limit. None in a successful response encodes as null. -/
def mmuHandleDetails (ranges : List TraceRange)
    (curve : Option (Int → Nat → List UtilWindow)) (window : List Nat) : MMUDetailsResponse :=
  match curve with
  | none => .dataError
  | some examples =>
    let (value, status) := GoLean.Strconv.ParseIntegers.parseUint 64 window 10 64
    if status != .ok then .invalidWindow
    else
      let duration := (BitVec.ofNat 64 value).toInt
      match examples duration 10 with
      | [] => .links none
      | items => .links (some (items.map fun item => newLinkedUtilWindow ranges item duration))

theorem mmuHandleDetails_lookupError (ranges : List TraceRange) (window : List Nat) :
    mmuHandleDetails ranges none window = .dataError := rfl

theorem mmuHandleDetails_missingWindow (ranges : List TraceRange)
    (curve : Int → Nat → List UtilWindow) :
    mmuHandleDetails ranges (some curve) [] = .invalidWindow := rfl

end GoLean.Internal.Trace.Traceviewer
