namespace GoLean.Text.Scanner

/-- Lookahead state for Go 1.27.0 text/scanner/scanner.go:304–326.
The input represents the outcomes of the delegated scanner.next helper for a
finite byte reader. A malformed decoding is encoded by -3, distinct from a
well-formed U+FFFD. errorLog records 1 for NUL and 2 for invalid UTF-8. -/
structure RuneLookahead where
  cached : Int
  input : List Int
  tokenPosition : Int
  line : Int
  errorLog : List Nat

def readRune (s : RuneLookahead) : RuneLookahead :=
  match s.input with
  | [] => { s with cached := -1 }
  | ch :: rest =>
    let errorLog := if ch == -3 then s.errorLog ++ [2]
                    else if ch == 0 then s.errorLog ++ [1] else s.errorLog
    { s with cached := if ch == -3 then 65533 else ch, input := rest, errorLog }

def peek (s : RuneLookahead) : RuneLookahead :=
  if s.cached == -2 then
    let next := readRune s
    if next.cached == 65279 then readRune next else next
  else s

def next (s : RuneLookahead) : Int × RuneLookahead :=
  let current := peek { s with tokenPosition := -1, line := 0 }
  let ch := current.cached
  (ch, if ch == -1 then current else readRune current)

theorem peek_cached (s : RuneLookahead) (initialized : s.cached ≠ -2) :
    peek s = s := by simp [peek, initialized]

private theorem readRune_tokenFields (s : RuneLookahead) :
    (readRune s).line = s.line ∧ (readRune s).tokenPosition = s.tokenPosition := by
  cases h : s.input <;> simp [readRune, h]

private theorem peek_tokenFields (s : RuneLookahead) :
    (peek s).line = s.line ∧ (peek s).tokenPosition = s.tokenPosition := by
  unfold peek
  simp only
  split
  · split
    · exact ⟨(readRune_tokenFields _).1.trans (readRune_tokenFields _).1,
             (readRune_tokenFields _).2.trans (readRune_tokenFields _).2⟩
    · exact readRune_tokenFields _
  · exact ⟨rfl, rfl⟩

private theorem next_invalidate (s : RuneLookahead) :
    (next s).2.line = 0 ∧ (next s).2.tokenPosition = -1 := by
  let cleared := { s with tokenPosition := -1, line := 0 }
  have fields := peek_tokenFields cleared
  change (if (peek cleared).cached == -1 then peek cleared else readRune (peek cleared)).line = 0 ∧
         (if (peek cleared).cached == -1 then peek cleared else readRune (peek cleared)).tokenPosition = -1
  by_cases eof : (peek cleared).cached = -1
  · simpa [eof, cleared] using fields
  · simpa [eof, cleared] using
      And.intro ((readRune_tokenFields (peek cleared)).1.trans fields.1)
        ((readRune_tokenFields (peek cleared)).2.trans fields.2)

theorem next_invalidatesLine (s : RuneLookahead) : (next s).2.line = 0 :=
  (next_invalidate s).1

end GoLean.Text.Scanner
