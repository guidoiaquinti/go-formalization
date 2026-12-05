namespace GoLean.Go.Types.DddErrPos

/-- Go 1.27.0, go/types/util.go:34 and errors.go:260–265,292–312.
Wrapping an ellipsis position in atPos retains the position, including
the zero token position when the parsed call has no ellipsis. -/
def dddErrPos (ellipsis : Nat) : Nat := ellipsis

def pointSpan (position : Nat) : Nat × Nat × Nat :=
  (position, position, position)

theorem dddErrPos_spec (ellipsis : Nat) : dddErrPos ellipsis = ellipsis := rfl

theorem dddErrPos_span (ellipsis : Nat) :
    pointSpan (dddErrPos ellipsis) = (ellipsis, ellipsis, ellipsis) := rfl

end GoLean.Go.Types.DddErrPos
