import GoLean.Text.Template.Parse.TreeLookahead

namespace GoLean.Text.Template.Parse

/-- Go 1.27.0, src/text/template/parse/parse.go:128–137 and
lex.go:38–58. Each loop iteration calls next once and skips only
itemSpace (tag 18). Fuel bounds the number of delegated next calls;
the claim covers traces that reach success or panic before exhaustion. -/
def parseTreeNextNonSpace (tokenType : token → Int) (fetch : FetchLookahead token lexer) :
    Nat → Option (Lookahead token lexer other) → LookaheadResult token lexer other
  | 0, tree => (none, tree)
  | fuel + 1, tree =>
    let next := parseTreeNext tree fetch
    match next.1 with
    | none => next
    | some token =>
      if tokenType token == 18 then parseTreeNextNonSpace tokenType fetch fuel next.2 else next

/-- Go 1.27.0, src/text/template/parse/parse.go:139–143.
Only after a successful non-space fetch does backup increment the count.
Successful next leaves an index from zero to two, so increment cannot wrap. -/
def parseTreePeekNonSpace (tree : Option (Lookahead token lexer other)) (tokenType : token → Int)
    (fetch : FetchLookahead token lexer) (fuel : Nat) : LookaheadResult token lexer other :=
  let next := parseTreeNextNonSpace tokenType fetch fuel tree
  match next.1 with
  | none => next
  | some _ => (next.1, next.2.map fun state => {state with peekCount := state.peekCount + 1})

theorem parseTreeNextNonSpace_stop (tree : Option (Lookahead token lexer other))
    (tokenType : token → Int) (fetch : FetchLookahead token lexer) (fuel : Nat) (item : token)
    (state : Option (Lookahead token lexer other)) (step : parseTreeNext tree fetch = (some item, state))
    (notSpace : tokenType item ≠ 18) :
    parseTreeNextNonSpace tokenType fetch (fuel + 1) tree = (some item, state) := by
  simp [parseTreeNextNonSpace, step, notSpace]

theorem parseTreeNextNonSpace_skip (tree : Option (Lookahead token lexer other))
    (tokenType : token → Int) (fetch : FetchLookahead token lexer) (fuel : Nat) (item : token)
    (state : Option (Lookahead token lexer other)) (step : parseTreeNext tree fetch = (some item, state))
    (space : tokenType item = 18) :
    parseTreeNextNonSpace tokenType fetch (fuel + 1) tree =
      parseTreeNextNonSpace tokenType fetch fuel state := by
  simp [parseTreeNextNonSpace, step, space]

theorem parseTreeNextNonSpace_failed (tree : Option (Lookahead token lexer other))
    (tokenType : token → Int) (fetch : FetchLookahead token lexer) (fuel : Nat)
    (state : Option (Lookahead token lexer other)) (step : parseTreeNext tree fetch = (none, state)) :
    parseTreeNextNonSpace tokenType fetch (fuel + 1) tree = (none, state) := by
  simp [parseTreeNextNonSpace, step]

theorem parseTreePeekNonSpace_success (tree : Option (Lookahead token lexer other))
    (tokenType : token → Int) (fetch : FetchLookahead token lexer) (fuel : Nat) (item : token)
    (state : Lookahead token lexer other)
    (step : parseTreeNextNonSpace tokenType fetch fuel tree = (some item, some state)) :
    parseTreePeekNonSpace tree tokenType fetch fuel =
      (some item, some ⟨state.slotZero, state.slotOne, state.slotTwo, state.peekCount + 1, state.untouched⟩) := by
  simp [parseTreePeekNonSpace, step]

theorem parseTreePeekNonSpace_failed (tree : Option (Lookahead token lexer other))
    (tokenType : token → Int) (fetch : FetchLookahead token lexer) (fuel : Nat)
    (state : Option (Lookahead token lexer other))
    (step : parseTreeNextNonSpace tokenType fetch fuel tree = (none, state)) :
    parseTreePeekNonSpace tree tokenType fetch fuel = (none, state) := by
  simp [parseTreePeekNonSpace, step]

end GoLean.Text.Template.Parse
