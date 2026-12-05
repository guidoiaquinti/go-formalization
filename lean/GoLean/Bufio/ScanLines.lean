import Init

namespace GoLean.Bufio

structure ScanSlice where
  storage : Option (List Nat)
  length : Nat

def ScanSlice.bytes (s : ScanSlice) : List Nat := (s.storage.getD []).take s.length

/-- Go 1.27.0 src/bufio/scan.go:345–350. Return a prefix that
excludes one trailing carriage return. The backing slice is preserved. -/
def dropCR (s : ScanSlice) : ScanSlice :=
  if s.bytes.getLast? = some 13 then {s with length := s.length - 1} else s

theorem dropCR_trailing (s : ScanSlice) (h : s.bytes.getLast? = some 13) :
    (dropCR s).length = s.length - 1 := by simp [dropCR, h]

abbrev ScanResult := Except Unit (Nat × ScanSlice)

/-- Go 1.27.0 src/bufio/scan.go:297–302. The reslice checks capacity:
an empty non-EOF argument can expose one byte when it has backing room. -/
def scanBytes (s : ScanSlice) (atEOF : Bool) : ScanResult :=
  if atEOF && s.length = 0 then .ok (0, ⟨none, 0⟩)
  else if (s.storage.getD []).isEmpty then .error ()
  else .ok (1, {s with length := 1})

theorem scanBytes_emptyEOF (s : ScanSlice) (empty : s.length = 0) :
    scanBytes s true = .ok (0, ⟨none, 0⟩) := by simp [scanBytes, empty]

/-- Go 1.27.0 src/bufio/scan.go:358–372. Consume through the first
newline, or return the remaining data when EOF ends a nonempty line. -/
def scanLines (s : ScanSlice) (atEOF : Bool) : ScanResult :=
  if atEOF && s.length = 0 then .ok (0, ⟨none, 0⟩)
  else
    match s.bytes.findIdx? (· == 10) with
    | some index => .ok (index + 1, dropCR {s with length := index})
    | none => if atEOF then .ok (s.length, dropCR s) else .ok (0, ⟨none, 0⟩)

theorem scanLines_noDelimiter (s : ScanSlice) (noneFound : s.bytes.findIdx? (· == 10) = none) :
    scanLines s false = .ok (0, ⟨none, 0⟩) := by
  simp [scanLines, noneFound]

end GoLean.Bufio
