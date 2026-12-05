import GoLean.Path.Filepath.Match

namespace GoLean.Path

private def badSuffix : Nat → List (BitVec 8) → Bool
  | 0, _ => false
  | _ + 1, [] => false
  | fuel + 1, byte :: rest =>
    let (_, chunk, remaining) := Filepath.scanChunk false (byte :: rest)
    let (_, _, bad) := Filepath.matchChunk false (chunk.map BitVec.toNat) []
    bad || badSuffix fuel remaining

/-- Slash matching shares the non-Windows filepath transitions, but validates
the remaining chunks after a mismatch. -/
def matchPath (pattern name : List (BitVec 8)) : Bool × Bool :=
  let (matched, bad) := Filepath.matchPath false pattern name
  if matched || bad then (matched, bad)
  else (false, badSuffix (pattern.length + 1) pattern)

theorem matchPath_empty (name : List (BitVec 8)) :
    matchPath [] name = (name.isEmpty, false) := by
  simp [matchPath, Filepath.matchPath_empty, badSuffix]

theorem matchPath_checksTail : matchPath [97, 42, 91] [98] = (false, true) := by decide

/-- Record the chunks in scan order, including the empty chunk after a
trailing run of stars. The scan budget agrees with the matching loop. -/
private def syntaxChunks : Nat → List (BitVec 8) → List (List Nat)
  | 0, _ | _ + 1, [] => []
  | fuel + 1, byte :: rest =>
    let (_, chunk, remaining) := Filepath.scanChunk false (byte :: rest)
    chunk.map BitVec.toNat :: syntaxChunks fuel remaining

private theorem badSuffix_chunks (fuel : Nat) (pattern : List (BitVec 8)) :
    badSuffix fuel pattern =
      (syntaxChunks fuel pattern).any (fun chunk => (Filepath.matchChunk false chunk []).2.2) := by
  induction fuel generalizing pattern with
  | zero => rfl
  | succ fuel ih =>
    cases pattern with
    | nil => rfl
    | cons byte rest => simp [badSuffix, syntaxChunks, ih]

/-- A successful non-Windows match or a syntax error is preserved. If the
match fails, the answer reports syntax errors in the full pattern, independent
of how much of the name matched before the failure. -/
theorem matchPath_spec (pattern name : List (BitVec 8)) :
    matchPath pattern name =
      match Filepath.matchPath false pattern name with
      | (true, bad) => (true, bad)
      | (false, true) => (false, true)
      | (false, false) =>
        (false, (syntaxChunks (pattern.length + 1) pattern).any
          (fun chunk => (Filepath.matchChunk false chunk (name.map BitVec.toNat)).2.2)) := by
  unfold matchPath
  cases Filepath.matchPath false pattern name with
  | mk matched bad =>
    cases matched <;> cases bad <;> simp [badSuffix_chunks]
    congr 1
    funext chunk
    exact Filepath.matchChunk_syntax_independent false chunk [] (name.map BitVec.toNat)

end GoLean.Path
