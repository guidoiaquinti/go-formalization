import GoLean.Text.Template.Parse.LexerBackupPeek

namespace GoLean.Text.Template.Parse

structure LexerTokenStart (width : Nat) (other : Type) where
  start : Int
  startLine : BitVec width
  untouched : other

/-- Go 1.27.0, src/text/template/parse/lex.go:192–196.
Count the LF bytes of the slice before moving the token start. -/
def lexerIgnore (lexer : Option (RuneLexer width (LexerTokenStart width other))) :
    Bool × Option (RuneLexer width (LexerTokenStart width other)) :=
  match lexer with
  | none => (true, none)
  | some old =>
    if old.untouched.start < 0 ∨ old.pos < old.untouched.start ∨ old.input.length < old.pos then
      (true, some old)
    else
      let consumed := (old.input.drop old.untouched.start.toNat).take
        (old.pos - old.untouched.start).toNat
      let line := old.line + BitVec.ofNat width (consumed.count 10)
      (false, some {old with line, untouched := {old.untouched with start := old.pos, startLine := line}})

theorem lexerIgnore_valid (old : RuneLexer width (LexerTokenStart width other))
    (start : 0 ≤ old.untouched.start) (ordered : old.untouched.start ≤ old.pos)
    (endBound : old.pos ≤ old.input.length) :
    let consumed := (old.input.drop old.untouched.start.toNat).take
      (old.pos - old.untouched.start).toNat
    let line := old.line + BitVec.ofNat width (consumed.count 10)
    lexerIgnore (some old) = (false, some ⟨old.input, old.pos, line, old.atEOF,
      ⟨old.pos, line, old.untouched.untouched⟩⟩) := by
  simp [lexerIgnore, Int.not_lt.mpr start, Int.not_lt.mpr ordered, Int.not_lt.mpr endBound]

theorem lexerIgnore_invalid (old : RuneLexer width (LexerTokenStart width other))
    (invalid : old.untouched.start < 0 ∨ old.pos < old.untouched.start ∨ old.input.length < old.pos) :
    lexerIgnore (some old) = (true, some old) := by
  simp [lexerIgnore, invalid]

theorem lexerIgnore_nil :
    lexerIgnore (none : Option (RuneLexer width (LexerTokenStart width other))) = (true, none) := rfl

end GoLean.Text.Template.Parse
