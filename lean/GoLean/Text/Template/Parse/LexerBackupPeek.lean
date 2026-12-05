import GoLean.Unicode.Utf8.DecodeLastRuneInString

namespace GoLean.Text.Template.Parse

structure RuneLexer (width : Nat) (other : Type) where
  input : List Nat
  pos : Int
  line : BitVec width
  atEOF : Bool
  untouched : other

abbrev RuneLexerResult (width : Nat) (other : Type) :=
  Option Int × Option (RuneLexer width other)

/-- Go 1.27.0, src/text/template/parse/lex.go:158–168.
Decode the final rune of the prefix only when EOF is clear and the
cursor is positive. An out-of-bounds prefix panics before any writes. -/
def lexerBackup (lexer : Option (RuneLexer width other)) : Bool × Option (RuneLexer width other) :=
  match lexer with
  | none => (true, none)
  | some old =>
    if old.atEOF || old.pos ≤ 0 then (false, some old)
    else if old.pos > old.input.length then (true, some old)
    else
      let (rune, runeWidth) := GoLean.Unicode.Utf8.decodeLastRuneInString (old.input.take old.pos.toNat)
      let line := if rune == 10 then old.line - 1 else old.line
      (false, some {old with pos := old.pos - runeWidth, line := line})

/-- Go 1.27.0, src/text/template/parse/lex.go:137–148. EOF is sticky: decoding a rune
does not clear a flag that was already set. -/
def lexerNext (lexer : Option (RuneLexer width other)) : RuneLexerResult width other :=
  match lexer with
  | none => (none, none)
  | some old =>
    if old.pos ≥ old.input.length then (some (-1), some {old with atEOF := true})
    else if old.pos < 0 then (none, some old)
    else
      let (rune, runeWidth) := GoLean.Unicode.Utf8.decodeRuneInString (old.input.drop old.pos.toNat)
      let line := if rune == 10 then old.line + 1 else old.line
      (some rune, some {old with pos := old.pos + runeWidth, line := line})

/-- Go 1.27.0, src/text/template/parse/lex.go:136–155.
Perform the same next step as Go and then invoke backup only on success. -/
def lexerPeek (lexer : Option (RuneLexer width other)) : RuneLexerResult width other :=
  let (rune, state) := lexerNext lexer
  match rune with
  | none => (none, state)
  | some rune =>
    let (panicked, state) := lexerBackup state
    (if panicked then none else some rune, state)

theorem lexerBackup_spec (old : RuneLexer width other) :
    lexerBackup (some old) =
      if old.atEOF || old.pos ≤ 0 then (false, some old)
      else if old.pos > old.input.length then (true, some old)
      else
        let (rune, runeWidth) := GoLean.Unicode.Utf8.decodeLastRuneInString (old.input.take old.pos.toNat)
        (false, some ⟨old.input, old.pos - runeWidth,
          old.line - (if rune == 10 then 1 else 0), old.atEOF, old.untouched⟩) := by
  by_cases noop : (old.atEOF || old.pos ≤ 0) = true
  · simp [lexerBackup, noop]
  · by_cases bounds : old.pos > old.input.length
    · simp [lexerBackup, noop, bounds]
    · cases h : GoLean.Unicode.Utf8.decodeLastRuneInString (old.input.take old.pos.toNat) with
      | mk rune runeWidth => by_cases newline : rune = 10 <;> simp [lexerBackup, noop, bounds, h, newline]

theorem lexerBackup_nil : lexerBackup (none : Option (RuneLexer width other)) = (true, none) := rfl

theorem lexerPeek_atEnd (old : RuneLexer width other) (atEnd : old.pos ≥ old.input.length) :
    lexerPeek (some old) = (some (-1), some {old with atEOF := true}) := by
  simp [lexerPeek, lexerNext, lexerBackup, atEnd]

theorem lexerPeek_beforeStart (old : RuneLexer width other) (negative : old.pos < 0) :
    lexerPeek (some old) = (none, some old) := by
  have before : ¬ old.pos ≥ old.input.length := by omega
  simp [lexerPeek, lexerNext, before, negative]

theorem lexerPeek_inBounds (old : RuneLexer width other) (start : 0 ≤ old.pos)
    (beforeEnd : old.pos < old.input.length) :
    let (rune, runeWidth) := GoLean.Unicode.Utf8.decodeRuneInString (old.input.drop old.pos.toNat)
    let afterNext : RuneLexer width other := ⟨old.input, old.pos + runeWidth,
      if rune == 10 then old.line + 1 else old.line, old.atEOF, old.untouched⟩
    let backed := lexerBackup (some afterNext)
    lexerPeek (some old) = (if backed.1 then none else some (Int.ofNat rune), backed.2) := by
  simp [lexerPeek, lexerNext, show ¬ old.pos ≥ old.input.length by omega,
    show ¬ old.pos < 0 by omega]

theorem lexerPeek_nil : lexerPeek (none : Option (RuneLexer width other)) = (none, none) := rfl

theorem lexerNext_atEnd (old : RuneLexer width other) (atEnd : old.pos ≥ old.input.length) :
    lexerNext (some old) = (some (-1), some {old with atEOF := true}) := by
  simp [lexerNext, atEnd]

theorem lexerNext_beforeStart (old : RuneLexer width other) (negative : old.pos < 0) :
    lexerNext (some old) = (none, some old) := by
  have before : ¬ old.pos ≥ old.input.length := by omega
  simp [lexerNext, before, negative]

theorem lexerNext_inBounds (old : RuneLexer width other) (start : 0 ≤ old.pos)
    (beforeEnd : old.pos < old.input.length) :
    let (rune, runeWidth) := GoLean.Unicode.Utf8.decodeRuneInString (old.input.drop old.pos.toNat)
    let afterNext : RuneLexer width other := ⟨old.input, old.pos + runeWidth,
      if rune == 10 then old.line + 1 else old.line, old.atEOF, old.untouched⟩
    lexerNext (some old) = (some (Int.ofNat rune), some afterNext) := by
  simp [lexerNext, show ¬ old.pos ≥ old.input.length by omega,
    show ¬ old.pos < 0 by omega]

theorem lexerNext_nil : lexerNext (none : Option (RuneLexer width other)) = (none, none) := rfl

end GoLean.Text.Template.Parse
