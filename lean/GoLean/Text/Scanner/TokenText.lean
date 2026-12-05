namespace GoLean.Text.Scanner

/-- State used by Go 1.27.0 src/text/scanner/scanner.go:770–791.
    For nonnegative positions the normalized slice is within the source array. -/
structure TokenTextState where
  start : Int
  stop : Int
  saved : List Nat

def tokenText (source : Array Nat) (s : TokenTextState) : List Nat × TokenTextState :=
  if s.start < 0 then ([], s)
  else
    let normalized := { s with stop := max s.start s.stop }
    let tail := (source.extract s.start.toNat normalized.stop.toNat).toList
    if s.saved.isEmpty then (tail, normalized)
    else
      let text := s.saved ++ tail
      (text, { normalized with start := normalized.stop, saved := text })

theorem tokenText_noToken (source : Array Nat) (s : TokenTextState) (h : s.start < 0) :
    tokenText source s = ([], s) := by
  simp [tokenText, h]

theorem tokenText_buffered (source : Array Nat) (s : TokenTextState)
    (h : 0 ≤ s.start) (saved : s.saved.isEmpty = false) :
    (tokenText source s).2.start = max s.start s.stop ∧
    (tokenText source s).2.stop = max s.start s.stop := by
  simp [tokenText, Int.not_lt.mpr h, saved]

end GoLean.Text.Scanner
