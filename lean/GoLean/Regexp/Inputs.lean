import Init

namespace GoLean.Regexp.Inputs

structure State where
  bytes : Int
  text : Nat
  reader : Nat
  position : Int
  atEnd : Bool

/-- Go 1.27.0 src/regexp/exec.go:56–59. Set the embedded byte input.
Slice token -1 represents nil; other tokens identify exact byte views. -/
def newBytes (s : State) (b : Int) : Nat × State :=
  (1, {s with bytes := b})

theorem newBytes_preservesReader (s : State) (b : Int) :
    (newBytes s b).2.reader = s.reader := rfl

/-- Go 1.27.0 src/regexp/exec.go:61–64. Set the embedded string input. -/
def newString (s : State) (text : Nat) : Nat × State :=
  (2, {s with text := text})

theorem newString_preservesBytes (s : State) (text : Nat) :
    (newString s text).2.bytes = s.bytes := rfl

/-- Go 1.27.0 src/regexp/exec.go:66–71. Install a RuneReader and reset
both fields that track read progress. -/
def newReader (s : State) (reader : Nat) : Nat × State :=
  (3, {s with reader := reader, position := 0, atEnd := false})

theorem newReader_resets (s : State) (reader : Nat) :
    (newReader s reader).2.position = 0 ∧ (newReader s reader).2.atEnd = false :=
  ⟨rfl, rfl⟩

/-- Go 1.27.0 src/regexp/exec.go:73–83. Clear at most one stored
input, preferring a nonnil byte slice and then a nonnil RuneReader. -/
def clear (s : State) : State :=
  if s.bytes ≠ -1 then {s with bytes := -1}
  else if s.reader ≠ 0 then {s with reader := 0}
  else {s with text := 0}

theorem clear_bytesFirst (s : State) (present : s.bytes ≠ -1) :
    clear s = {s with bytes := -1} := by simp [clear, present]

/-- Go 1.27.0 src/regexp/exec.go:85–93. Selection order is reader,
nonnil bytes, then string. Only in-memory variants report a byte length. -/
def init (s : State) (reader : Nat) (bytes : Int) (text byteLength textLength : Nat) :
    Nat × Nat × State :=
  if reader ≠ 0 then (3, 0, (newReader s reader).2)
  else if bytes ≠ -1 then (1, byteLength, (newBytes s bytes).2)
  else (2, textLength, (newString s text).2)

theorem init_readerFirst (s : State) (reader : Nat) (bytes : Int)
    (text byteLength textLength : Nat) (present : reader ≠ 0) :
    init s reader bytes text byteLength textLength = (3, 0, (newReader s reader).2) := by
  simp [init, present]

end GoLean.Regexp.Inputs
