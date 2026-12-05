import GoLean.Text.Template.Parse.TreeBackupTokens

namespace GoLean.Text.Template.Parse

structure LookaheadContext (lexer other : Type) where
  lexerState : Option lexer
  otherState : other

abbrev Lookahead (token lexer other : Type) := BackupTokensState token (LookaheadContext lexer other)
abbrev LookaheadResult (token lexer other : Type) :=
  Option token × Option (Lookahead token lexer other)

abbrev FetchLookahead (token lexer : Type) := lexer → Option token × lexer

private def lookaheadAt (tree : Lookahead token lexer other) (index : Int) : Option token :=
  if index == 0 then some tree.slotZero
  else if index == 1 then some tree.slotOne
  else if index == 2 then some tree.slotTwo else none

private def fetchIntoSlotZero (state : Lookahead token lexer other)
    (fetch : FetchLookahead token lexer) : LookaheadResult token lexer other :=
  match state.untouched.lexerState with
  | none => (none, some state)
  | some lexer =>
    let (result, updatedLexer) := fetch lexer
    let updated := {state with untouched := {state.untouched with lexerState := some updatedLexer}}
    (result, some (match result with | none => updated | some token => {updated with slotZero := token}))

/-- Go 1.27.0, src/text/template/parse/parse.go:87–95.
Decrement positive lookahead before indexing. A nonpositive count
fetches into slot zero and indexes using the unchanged count. -/
def parseTreeNext (tree : Option (Lookahead token lexer other)) (fetch : FetchLookahead token lexer) :
    LookaheadResult token lexer other :=
  match tree with
  | none => (none, none)
  | some old =>
    if old.peekCount > 0 then
      let updated := {old with peekCount := old.peekCount - 1}
      (lookaheadAt updated updated.peekCount, some updated)
    else
      let (fetched, updated) := fetchIntoSlotZero old fetch
      (fetched.bind (fun _ => updated.bind (lookaheadAt · old.peekCount)), updated)

/-- Go 1.27.0, src/text/template/parse/parse.go:117–125.
With no buffered token, set the count before requesting the next lexer
item. With a positive count, only read the corresponding buffered slot. -/
def parseTreePeek (tree : Option (Lookahead token lexer other)) (fetch : FetchLookahead token lexer) :
    LookaheadResult token lexer other :=
  match tree with
  | none => (none, none)
  | some old =>
    if old.peekCount > 0 then (lookaheadAt old (old.peekCount - 1), some old)
    else fetchIntoSlotZero {old with peekCount := 1} fetch

theorem parseTreeNext_buffered (old : Lookahead token lexer other) (fetch : FetchLookahead token lexer)
    (positive : 0 < old.peekCount) :
    parseTreeNext (some old) fetch =
      (lookaheadAt old (old.peekCount - 1), some {old with peekCount := old.peekCount - 1}) := by
  simp [parseTreeNext, positive, lookaheadAt]

theorem parseTreePeek_buffered (old : Lookahead token lexer other) (fetch : FetchLookahead token lexer)
    (positive : 0 < old.peekCount) :
    parseTreePeek (some old) fetch = (lookaheadAt old (old.peekCount - 1), some old) := by
  simp [parseTreePeek, positive]

theorem parseTreeNext_fetched (old : Lookahead token lexer other) (fetch : FetchLookahead token lexer)
    (count : old.peekCount ≤ 0) (state newState : lexer) (value : token)
    (attached : old.untouched.lexerState = some state) (fetched : fetch state = (some value, newState)) :
    parseTreeNext (some old) fetch =
      (if old.peekCount == 0 then some value else none,
        some ⟨value, old.slotOne, old.slotTwo, old.peekCount, ⟨some newState, old.untouched.otherState⟩⟩) := by
  have one : old.peekCount ≠ 1 := by omega
  have two : old.peekCount ≠ 2 := by omega
  simp [parseTreeNext, show ¬ 0 < old.peekCount by omega, fetchIntoSlotZero, attached,
    fetched, lookaheadAt, one, two, beq_iff_eq]

theorem parseTreePeek_fetched (old : Lookahead token lexer other) (fetch : FetchLookahead token lexer)
    (count : old.peekCount ≤ 0) (state newState : lexer) (value : token)
    (attached : old.untouched.lexerState = some state) (fetched : fetch state = (some value, newState)) :
    parseTreePeek (some old) fetch =
      (some value, some ⟨value, old.slotOne, old.slotTwo, 1, ⟨some newState, old.untouched.otherState⟩⟩) := by
  simp [parseTreePeek, show ¬ 0 < old.peekCount by omega, fetchIntoSlotZero, attached, fetched]

theorem parseTreeNext_nilLexer (old : Lookahead token lexer other) (fetch : FetchLookahead token lexer)
    (count : old.peekCount ≤ 0) (missing : old.untouched.lexerState = none) :
    parseTreeNext (some old) fetch = (none, some old) := by
  simp [parseTreeNext, show ¬ 0 < old.peekCount by omega, fetchIntoSlotZero, missing]

theorem parseTreePeek_nilLexer (old : Lookahead token lexer other) (fetch : FetchLookahead token lexer)
    (count : old.peekCount ≤ 0) (missing : old.untouched.lexerState = none) :
    parseTreePeek (some old) fetch = (none, some {old with peekCount := 1}) := by
  simp [parseTreePeek, show ¬ 0 < old.peekCount by omega, fetchIntoSlotZero, missing]

theorem parseTreeNext_nil (fetch : FetchLookahead token lexer) :
    parseTreeNext (other := other) none fetch = (none, none) := rfl

theorem parseTreePeek_nil (fetch : FetchLookahead token lexer) :
    parseTreePeek (other := other) none fetch = (none, none) := rfl

end GoLean.Text.Template.Parse
