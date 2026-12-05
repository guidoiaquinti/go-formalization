namespace GoLean.Text.Scanner

/-- State read by Go 1.27.0 text/scanner.Scanner.Pos (scanner.go:748–765),
with the integer operations at the 64-bit Go int width. -/
structure PosState where
  filename : List UInt8
  srcBufOffset : Int64
  srcPos : Int64
  lastCharLen : Int64
  line : Int64
  column : Int64
  lastLineLen : Int64

structure CurrentPosition where
  filename : List UInt8
  offset : Int64
  line : Int64
  column : Int64

def pos (s : PosState) : CurrentPosition :=
  let offset := s.srcBufOffset + s.srcPos - s.lastCharLen
  if s.column > 0 then ⟨s.filename, offset, s.line, s.column⟩
  else if s.lastLineLen > 0 then ⟨s.filename, offset, s.line - 1, s.lastLineLen⟩
  else ⟨s.filename, offset, 1, 1⟩

theorem pos_newline (s : PosState) (column : ¬ s.column > 0) (previous : s.lastLineLen > 0) :
    (pos s).line = s.line - 1 ∧ (pos s).column = s.lastLineLen := by
  simp [pos, column, previous]

theorem pos_initial (s : PosState) (column : ¬ s.column > 0) (previous : ¬ s.lastLineLen > 0) :
    (pos s).line = 1 ∧ (pos s).column = 1 := by
  simp [pos, column, previous]

end GoLean.Text.Scanner
