import GoLean.Path.Filepath.GetEsc

namespace GoLean.Path.Filepath

private inductive Atom where
  | literal (byte : Nat)
  | anyRune
  | characterClass (negated : Bool) (intervals : List (Nat × Nat))

private def parseClass (windows : Bool) :
    Nat → List (Nat × Nat) → List Nat → Option (List (Nat × Nat) × List Nat)
  | 0, _, _ => none
  | fuel + 1, acc, input =>
    if input.head? == some 93 && !acc.isEmpty then some (acc, input.drop 1)
    else
      let (lo, tail, bad) := getEsc windows input
      if bad then none
      else if tail.head? == some 45 then
        let (hi, rest, bad) := getEsc windows (tail.drop 1)
        if bad then none else parseClass windows fuel ((lo, hi) :: acc) rest
      else parseClass windows fuel ((lo, lo) :: acc) tail

private def parseChunk (windows : Bool) : Nat → List Nat → Option (List Atom)
  | 0, _ => none
  | _ + 1, [] => some []
  | fuel + 1, byte :: tail => do
    if byte = 91 then
      let negated := tail.head? == some 94
      let body := if negated then tail.drop 1 else tail
      let (intervals, rest) ← parseClass windows (body.length + 1) [] body
      return Atom.characterClass negated intervals :: (← parseChunk windows fuel rest)
    else if byte = 63 then
      return Atom.anyRune :: (← parseChunk windows fuel tail)
    else if byte = 92 && !windows then
      match tail with
      | [] => none
      | literal :: rest => return Atom.literal literal :: (← parseChunk windows fuel rest)
    else return Atom.literal byte :: (← parseChunk windows fuel tail)

private def consume (windows : Bool) (atom : Atom) (input : List Nat) : Option (List Nat) :=
  match input with
  | [] => none
  | byte :: tail =>
    match atom with
    | .literal lit => if byte = lit then some tail else none
    | .anyRune =>
      if byte = (if windows then 92 else 47) then none
      else some (input.drop (GoLean.Unicode.Utf8.decodeNonempty byte tail).2)
    | .characterClass negated intervals =>
      let (rune, width) := GoLean.Unicode.Utf8.decodeNonempty byte tail
      let member := intervals.any fun (lo, hi) => lo ≤ rune && rune ≤ hi
      if member == negated then none else some (input.drop width)

def matchChunk (windows : Bool) (chunk input : List Nat) : List Nat × Bool × Bool :=
  match parseChunk windows (chunk.length + 1) chunk with
  | none => ([], false, true)
  | some atoms =>
    match atoms.foldlM (fun rest atom => consume windows atom rest) input with
    | none => ([], false, false)
    | some rest => (rest, true, false)

theorem matchChunk_empty (windows : Bool) (input : List Nat) :
    matchChunk windows [] input = (input, true, false) := rfl

theorem matchChunk_invalidAfterMismatch :
    matchChunk false [97, 91] [98] = ([], false, true) := by decide

theorem matchChunk_questionSeparator :
    matchChunk false [63] [47] = ([], false, false) ∧
    matchChunk true [63] [47] = ([], true, false) := by decide

theorem matchChunk_classRange :
    matchChunk false [91, 97, 45, 99, 93] [98, 120] = ([120], true, false) := by decide

/-- Successful matching consumes one byte for a literal and one decoded
rune for a wildcard or character class. The returned width counts bytes. -/
private def atomWidth (windows : Bool) (atom : Atom) : List Nat → Option Nat
  | [] => none
  | byte :: tail =>
    match atom with
    | .literal expected => if expected = byte then some 1 else none
    | .anyRune =>
      if byte = (if windows then 92 else 47) then none
      else some (GoLean.Unicode.Utf8.decodeRuneInString (byte :: tail)).2
    | .characterClass negated intervals =>
      let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString (byte :: tail)
      let inside := intervals.any fun range => decide (range.1 ≤ rune ∧ rune ≤ range.2)
      if inside != negated then some width else none

private theorem consume_width (windows : Bool) (atom : Atom) (input : List Nat) :
    consume windows atom input = (atomWidth windows atom input).map (fun width => input.drop width) := by
  cases input with
  | nil => cases atom <;> rfl
  | cons byte tail =>
    cases atom with
    | literal expected =>
      by_cases same : byte = expected
      · subst expected
        simp [consume, atomWidth]
      · have swapped : expected ≠ byte := Ne.symm same
        simp [consume, atomWidth, same, swapped]
    | anyRune =>
      by_cases separator : byte = (if windows then 92 else 47) <;>
        simp [consume, atomWidth, separator, GoLean.Unicode.Utf8.decodeRuneInString]
    | characterClass negated intervals =>
      cases decoded : GoLean.Unicode.Utf8.decodeNonempty byte tail with
      | mk rune width =>
        simp only [consume, atomWidth, GoLean.Unicode.Utf8.decodeRuneInString, decoded,
          Bool.decide_and]
        cases negated <;> cases (intervals.any fun (lo, hi) => lo ≤ rune && rune ≤ hi) <;> rfl

private def consumedSuffix (windows : Bool) : List Atom → List Nat → Option (List Nat)
  | [], input => some input
  | atom :: rest, input => do
    let width ← atomWidth windows atom input
    consumedSuffix windows rest (input.drop width)

private theorem consume_all (windows : Bool) (atoms : List Atom) (input : List Nat) :
    atoms.foldlM (fun rest atom => consume windows atom rest) input =
      consumedSuffix windows atoms input := by
  induction atoms generalizing input with
  | nil => rfl
  | cons atom rest ih =>
    rw [List.foldlM_cons, consume_width]
    cases width : atomWidth windows atom input <;> simp [consumedSuffix, width, ih]

/-- Syntax is determined by the complete chunk even if matching an early
atom fails. A successful match returns precisely the unconsumed suffix. -/
theorem matchChunk_spec (windows : Bool) (chunk input : List Nat) :
    matchChunk windows chunk input =
      match parseChunk windows (chunk.length + 1) chunk with
      | none => ([], false, true)
      | some atoms =>
        let suffix := consumedSuffix windows atoms input
        (suffix.getD [], suffix.isSome, false) := by
  unfold matchChunk
  cases parsed : parseChunk windows (chunk.length + 1) chunk with
  | none => rfl
  | some atoms =>
    simp only [consume_all]
    cases consumedSuffix windows atoms input <;> rfl

theorem matchChunk_syntax_independent (windows : Bool) (chunk first second : List Nat) :
    (matchChunk windows chunk first).2.2 = (matchChunk windows chunk second).2.2 := by
  simp only [matchChunk_spec]
  cases parseChunk windows (chunk.length + 1) chunk <;> rfl

end GoLean.Path.Filepath
