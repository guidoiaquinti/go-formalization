import Init

namespace GoLean.Regexp.InputReader

structure RuneReply where
  rune : Int
  width : Int
  hasError : Bool

structure State where
  position : Int
  atEnd : Bool
  replies : List RuneReply
  calls : Nat

/-- Go 1.27.0 src/regexp/regexp.go:460–472. Reject an unexpected
position before EOT without reading, but still invoke ReadRune
once atEOT is set. Errors set EOT and leave the position unchanged. -/
def step (s : State) (position : Int) : (Int × Int) × State :=
  if !s.atEnd && position != s.position then ((-1, 0), s)
  else
    let response := s.replies.headD ⟨0, 0, true⟩
    let next := {s with replies := s.replies.drop 1, calls := s.calls + 1}
    if response.hasError then ((-1, 0), {next with atEnd := true})
    else ((response.rune, response.width), {next with position := s.position + response.width})

theorem step_wrongPosition (s : State) (position : Int) (live : s.atEnd = false)
    (wrong : position ≠ s.position) : step s position = ((-1, 0), s) := by
  simp [step, live, wrong]

/-- Go 1.27.0 src/regexp/regexp.go:474–476. A RuneReader has no non-consuming lookahead. -/
def canCheckPrefix (_ : Option State) : Bool := false

theorem canCheckPrefix_false (s : Option State) : canCheckPrefix s = false := rfl

/-- Go 1.27.0 src/regexp/regexp.go:478–480. The prefix argument is unused. -/
def hasPrefix (_ : Option State) (_ : Option (List Nat)) : Bool := false

theorem hasPrefix_false (s : Option State) (needle : Option (List Nat)) :
    hasPrefix s needle = false := rfl

/-- Go 1.27.0 src/regexp/regexp.go:482–484. The input cannot search a prefix. -/
def index (_ : Option State) (_ : Option (List Nat)) (_ : Int) : Int := -1

theorem index_absent (s : Option State) (needle : Option (List Nat)) (position : Int) :
    index s needle position = -1 := rfl

/-- Go 1.27.0 src/regexp/regexp.go:486–488. The unused context word is zero. -/
def context (_ : Option State) (_ : Int) : Nat := 0

theorem context_zero (s : Option State) (position : Int) : context s position = 0 := rfl

end GoLean.Regexp.InputReader
