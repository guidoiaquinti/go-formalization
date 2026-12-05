namespace GoLean.Compress.Lzw

structure Decoder where
  literalWidth : Nat
  width : Nat
  hi : Nat
  overflow : Nat
  last : Option Nat := none
  dictionary : Array (Nat × Nat) := #[]
  output : Array Nat := #[]
  unread : Array Nat := #[]
  error : String := "ok"
  consumed : Nat := 0

def Decoder.fresh (literalWidth : Nat) : Decoder :=
  ⟨literalWidth, literalWidth + 1, 2^literalWidth + 1, 2^(literalWidth + 1),
    none, #[], #[], #[], "ok", 0⟩

private def Decoder.clear (s : Decoder) : Nat := 2^s.literalWidth
private def Decoder.eof (s : Decoder) : Nat := s.clear + 1

private def Decoder.expand (s : Decoder) (code : Nat) (tail : List Nat) : Nat → List Nat
  | 0 => tail
  | fuel + 1 =>
    if code < s.clear then code :: tail
    else match s.dictionary[code - s.eof]? with
      | none => tail
      | some (previous, suffix) => s.expand previous (suffix :: tail) fuel

private def Decoder.save (s : Decoder) (expansion : List Nat) : Decoder :=
  match s.last, expansion with
  | some last, first :: _ =>
    let index := s.hi - s.eof
    let table := if index < s.dictionary.size then s.dictionary.set! index (last, first)
      else
        (s.dictionary ++ Array.replicate (index - s.dictionary.size) (0, 0)).push (last, first)
    {s with dictionary := table}
  | _, _ => s

private def Decoder.advance (s : Decoder) (code : Nat) : Decoder :=
  let next := s.hi + 1
  if next < s.overflow then {s with last := some code, hi := next}
  else if s.width = 12 then {s with last := none}
  else {s with last := some code, hi := next, width := s.width + 1, overflow := s.overflow * 2}

private def finish (s : Decoder) (problem : String) : Decoder :=
  {s with error := problem, unread := s.output, output := #[]}

/-- Go 1.27.0 reader.go:139–225. Supplied events stand in for readLSB/readMSB.
Successful codes are nonnegative, -1 is EOF, and other negatives are source errors. -/
def readerDecode (s : Decoder) : List Int → Decoder
  | [] => finish s "unexpectedEOF"
  | event :: more =>
    let consumed := {s with consumed := s.consumed + 1}
    if event < 0 then finish consumed (if event = -1 then "unexpectedEOF" else "source")
    else
      let code := event.toNat
      if code = s.clear then
        readerDecode { consumed with
          width := s.literalWidth + 1
          hi := s.eof
          overflow := 2^(s.literalWidth + 1)
          last := none } more
      else if code = s.eof then finish consumed "EOF"
      else if code > s.hi then finish consumed "invalid"
      else
        let expansion := if code = s.hi then
          match s.last with
          | none => s.expand code [] (s.dictionary.size + 1)
          | some last =>
            let previous := s.expand last [] (s.dictionary.size + 1)
            previous ++ previous.take 1
          else s.expand code [] (s.dictionary.size + 1)
        let updated := (consumed.save expansion).advance code
        let pending := {updated with output := updated.output ++ expansion.toArray}
        if pending.output.size ≥ 4096 then finish pending pending.error
        else readerDecode pending more

/-- Expand a dictionary code by following its prefix chain, then appending
each saved suffix after the prefix expansion has returned. -/
private def expandPrefix (s : Decoder) (code : Nat) : Nat → List Nat
  | 0 => []
  | budget + 1 =>
    if code < 2 ^ s.literalWidth then [code]
    else match s.dictionary[code - (2 ^ s.literalWidth + 1)]? with
      | none => []
      | some (previous, suffix) => expandPrefix s previous budget ++ [suffix]

private theorem expand_eq_prefix (s : Decoder) (code : Nat) (tail : List Nat) (budget : Nat) :
    s.expand code tail budget = expandPrefix s code budget ++ tail := by
  induction budget generalizing code tail with
  | zero => rfl
  | succ budget ih =>
    by_cases literal : code < 2 ^ s.literalWidth
    · simp [Decoder.expand, expandPrefix, Decoder.clear, literal]
    · cases entry : s.dictionary[code - (2 ^ s.literalWidth + 1)]? with
      | none => simp [Decoder.expand, expandPrefix, Decoder.clear, Decoder.eof, literal, entry]
      | some codeSuffix =>
        rcases codeSuffix with ⟨previous, suffix⟩
        simp [Decoder.expand, expandPrefix, Decoder.clear, Decoder.eof, literal, entry, ih,
          List.append_assoc]

/-- A terminal code or source error transfers every buffered byte to the
unread output. The code reader is called once, and no later event is read. -/
theorem readerDecode_terminal (s : Decoder) (more : List Int) :
    readerDecode s (-1 :: more) =
      {s with
        consumed := s.consumed + 1, error := "unexpectedEOF",
        unread := s.output, output := #[]} ∧
    readerDecode s (Int.ofNat (2 ^ s.literalWidth + 1) :: more) =
      {s with consumed := s.consumed + 1, error := "EOF", unread := s.output, output := #[]} := by
  constructor
  · simp [readerDecode, finish]
  · have distinct : 2 ^ s.literalWidth + 1 ≠ 2 ^ s.literalWidth := by omega
    have nonnegative : ¬ (Int.ofNat (2 ^ s.literalWidth + 1)) < 0 :=
      Int.not_lt.mpr (Int.natCast_nonneg _)
    have castBack : (Int.ofNat (2 ^ s.literalWidth + 1)).toNat = 2 ^ s.literalWidth + 1 := rfl
    simp only [readerDecode, nonnegative, ↓reduceIte, castBack,
      Decoder.clear, Decoder.eof, finish, distinct]

theorem readerDecode_sourceError (s : Decoder) (event : Int) (more : List Int)
    (source : event < -1) :
    readerDecode s (event :: more) =
      {s with consumed := s.consumed + 1, error := "source", unread := s.output, output := #[]} := by
  have neg : event < 0 := by omega
  have ne : event ≠ -1 := by omega
  simp [readerDecode, finish, neg, ne]

theorem readerDecode_invalidCode (s : Decoder) (code : Nat) (more : List Int)
    (nonSpecial : 2 ^ s.literalWidth + 1 < code) (unknown : s.hi < code) :
    readerDecode s (code :: more) =
      {s with consumed := s.consumed + 1, error := "invalid", unread := s.output, output := #[]} := by
  have neClear : code ≠ 2 ^ s.literalWidth := by omega
  have neEOF : code ≠ 2 ^ s.literalWidth + 1 := by omega
  simp [readerDecode, Decoder.clear, Decoder.eof, finish, neClear, neEOF, unknown]

/-- A clear discards the previous-code marker and resets the code space.
Pending output and backing dictionary cells remain undisturbed. -/
theorem readerDecode_clear (s : Decoder) (more : List Int) :
    readerDecode s (Int.ofNat (2 ^ s.literalWidth) :: more) =
      readerDecode {s with
        consumed := s.consumed + 1, width := s.literalWidth + 1,
        hi := 2 ^ s.literalWidth + 1, overflow := 2 ^ (s.literalWidth + 1), last := none} more := by
  have nonnegative : ¬ (Int.ofNat (2 ^ s.literalWidth)) < 0 :=
    Int.not_lt.mpr (Int.natCast_nonneg _)
  have castBack : (Int.ofNat (2 ^ s.literalWidth)).toNat = 2 ^ s.literalWidth := rfl
  simp only [readerDecode, nonnegative, ↓reduceIte, castBack, Decoder.clear, Decoder.eof]

private def dictionaryAfter (s : Decoder) (bytes : List Nat) : Array (Nat × Nat) :=
  match s.last, bytes with
  | some last, first :: _ =>
    let index := s.hi - (2 ^ s.literalWidth + 1)
    if index < s.dictionary.size then s.dictionary.set! index (last, first)
    else (s.dictionary ++ Array.replicate (index - s.dictionary.size) (0, 0)).push (last, first)
  | _, _ => s.dictionary

private theorem consume_save (s : Decoder) (bytes : List Nat) :
    ({s with consumed := s.consumed + 1} : Decoder).save bytes =
      { s with consumed := s.consumed + 1, dictionary := dictionaryAfter s bytes } := by
  cases hLast : s.last <;> cases bytes <;>
    simp [Decoder.save, dictionaryAfter, Decoder.eof, Decoder.clear, hLast]

private def codeAfter (s : Decoder) (code : Nat) (output : Array Nat) : Decoder :=
  let next := s.hi + 1
  let grow := s.overflow ≤ next
  let saturated := grow ∧ s.width = 12
  {s with
    output
    last := if saturated then none else some code
    hi := if saturated then s.hi else next
    width := if grow ∧ ¬ saturated then s.width + 1 else s.width
    overflow := if grow ∧ ¬ saturated then s.overflow * 2 else s.overflow}

private theorem advance_output (s : Decoder) (code : Nat) (bytes : List Nat) :
    { s.advance code with output := (s.advance code).output ++ bytes.toArray } =
      codeAfter s code (s.output ++ bytes.toArray) := by
  by_cases room : s.hi + 1 < s.overflow
  · have noGrow : ¬ s.overflow ≤ s.hi + 1 := by omega
    simp [Decoder.advance, codeAfter, room, noGrow]
  · have grow : s.overflow ≤ s.hi + 1 := by omega
    by_cases full : s.width = 12 <;> simp [Decoder.advance, codeAfter, room, grow, full]

private theorem advance_output_error (s : Decoder) (code : Nat) :
    (s.advance code).output = s.output ∧ (s.advance code).error = s.error := by
  by_cases room : s.hi + 1 < s.overflow
  · simp [Decoder.advance, room]
  · by_cases full : s.width = 12 <;> simp [Decoder.advance, room, full]

/-- One successful code appends its expansion, inserts the previous code
and the current expansion's head, and advances the code space. At 4096
bytes the batch yields immediately; below that threshold it reads again. -/
theorem readerDecode_data (s : Decoder) (code : Nat) (more : List Int)
    (notClear : code ≠ 2 ^ s.literalWidth) (notEOF : code ≠ 2 ^ s.literalWidth + 1)
    (known : code ≤ s.hi) :
    let budget := s.dictionary.size + 1
    let bytes := match s.last with
      | some last =>
        if code = s.hi then
          let previous := expandPrefix s last budget
          previous ++ previous.take 1
        else expandPrefix s code budget
      | none => expandPrefix s code budget
    let output := s.output ++ bytes.toArray
    let pending := codeAfter
      {s with consumed := s.consumed + 1, dictionary := dictionaryAfter s bytes}
      code output
    readerDecode s (code :: more) =
      if output.size < 4096 then readerDecode pending more
      else {pending with output := #[], unread := output} := by
  have notUnknown : ¬ s.hi < code := by omega
  have nonnegative : ¬ (code : Int) < 0 := Int.not_lt.mpr (Int.natCast_nonneg _)
  simp only [readerDecode, nonnegative, ↓reduceIte,
    Int.toNat_natCast, Decoder.clear, Decoder.eof, notClear, notEOF, notUnknown,
    expand_eq_prefix, List.append_nil, consume_save, advance_output]
  cases hLast : s.last <;> by_cases forward : code = s.hi <;>
    simp [forward, finish, codeAfter, (advance_output_error _ _).1,
      (advance_output_error _ _).2, ← Nat.not_le, ite_not]

private def drain (s : Decoder) (size : Nat) : List Nat × String × Decoder :=
  if s.unread.isEmpty then ([], s.error, s)
  else
    let count := min size s.unread.size
    ((s.unread.extract 0 count).toList, "ok", {s with unread := s.unread.extract count s.unread.size})

/-- Go 1.27.0 reader.go:122–134. The supplied events end with a terminal
event if they do not produce a flush, so one decode produces bytes or an error. -/
def readerRead (s : Decoder) (size : Nat) (events : List Int) : List Nat × String × Decoder :=
  if !s.unread.isEmpty || s.error != "ok" then drain s size
  else drain (readerDecode s events) size

theorem readerDecode_eof (width : Nat) :
    (readerDecode (Decoder.fresh width) [-1]).error = "unexpectedEOF" := rfl

theorem readerRead_pending (s : Decoder) (size : Nat) (events : List Int)
    (h : s.unread.isEmpty = false) :
    (readerRead s size events).2.1 = "ok" := by
  simp [readerRead, drain, h]


theorem readerDecode_forwardCodeAndClear :
    let decoded := readerDecode (Decoder.fresh 2) [1, 6, 4, 2, 5]
    decoded.unread = #[1, 1, 1, 2] ∧ decoded.error = "EOF" ∧
      decoded.width = 3 ∧ decoded.hi = 6 ∧ decoded.last = some 2 :=
  by simp [readerDecode, Decoder.fresh, Decoder.clear, Decoder.eof,
    Decoder.expand, Decoder.save, Decoder.advance, finish]

theorem readerDecode_clearBeforeEof :
    let decoded := readerDecode (Decoder.fresh 2) [1, 4, 5]
    decoded.unread = #[1] ∧ decoded.error = "EOF" ∧
      decoded.width = 3 ∧ decoded.hi = 5 ∧ decoded.last = none := by
  simp [readerDecode, Decoder.fresh, Decoder.clear, Decoder.eof,
    Decoder.expand, Decoder.save, Decoder.advance, finish]

theorem readerDecode_growsBeforeSourceError :
    let decoded := readerDecode (Decoder.fresh 2) [0, 1, 2, -2]
    decoded.width = 4 ∧ decoded.hi = 8 ∧ decoded.overflow = 16 ∧
      decoded.unread = #[0, 1, 2] ∧ decoded.error = "source" :=
  by simp [readerDecode, Decoder.fresh, Decoder.clear, Decoder.eof,
    Decoder.expand, Decoder.save, Decoder.advance, finish]

theorem readerRead_defersDecodedError :
    let (bytes, err, next) := readerRead (Decoder.fresh 2) 2 [1, 6, 4, 2, 5]
    bytes = [1, 1] ∧ err = "ok" ∧ next.unread = #[1, 2] ∧ next.error = "EOF" :=
  by simp [readerDecode, Decoder.fresh, Decoder.clear, Decoder.eof,
    Decoder.expand, Decoder.save, Decoder.advance, finish, readerRead, drain]

theorem readerRead_splitsPending (s : Decoder) (size : Nat) (events : List Int)
    (pending : s.unread.isEmpty = false) :
    let count := min size s.unread.size
    readerRead s size events =
      ((s.unread.extract 0 count).toList, "ok",
        {s with unread := s.unread.extract count s.unread.size}) := by
  simp [readerRead, drain, pending]

set_option maxHeartbeats 800000 in
/-- A decode batch produces buffered output or a stored error, so the read
loop can return after checking the new state. -/
private theorem readerDecode_returns (s : Decoder) (events : List Int) :
    (readerDecode s events).unread.isEmpty = false ∨
      (readerDecode s events).error ≠ "ok" := by
  have flush (pending : Decoder) (ready : pending.output.size ≥ 4096) :
      (finish pending pending.error).unread.isEmpty = false := by
    change pending.output.isEmpty = false
    cases h : pending.output.isEmpty with
    | false => rfl
    | true =>
      have zero := Array.isEmpty_iff_size_eq_zero.mp h
      omega
  induction events generalizing s with
  | nil => simp [readerDecode, finish]
  | cons event more ih =>
    unfold readerDecode
    dsimp only
    split
    · split <;> simp [finish]
    · split
      · exact ih _
      · split
        · simp [finish]
        · split
          · simp [finish]
          · repeat first
              | solve
                | exact ih _
                | rename_i ready
                  exact Or.inl (flush _ ready)
              | split

/-- A stored error is returned without consuming any events after the
buffered output has drained. -/
theorem readerRead_storedError (s : Decoder) (size : Nat) (events : List Int)
    (empty : s.unread.isEmpty = true) (failed : s.error ≠ "ok") :
    readerRead s size events = ([], s.error, s) := by
  simp [readerRead, drain, empty, failed]

/-- With no buffered output or stored error, reading decodes one batch.
A batch with no output has a stored error. A batch with output returns the
requested prefix and leaves the rest buffered, even if it ended in error. -/
theorem readerRead_decodeBatch (s : Decoder) (size : Nat) (events : List Int)
    (empty : s.unread.isEmpty = true) (ready : s.error = "ok") :
    let decoded := readerDecode s events
    if decoded.unread.isEmpty then
      readerRead s size events = ([], decoded.error, decoded) ∧ decoded.error ≠ "ok"
    else
      let count := min size decoded.unread.size
      readerRead s size events =
        ((decoded.unread.extract 0 count).toList, "ok",
          {decoded with unread := decoded.unread.extract count decoded.unread.size}) := by
  dsimp only
  cases h : (readerDecode s events).unread.isEmpty with
  | false => simp [readerRead, drain, empty, ready, h]
  | true =>
    have failed := readerDecode_returns s events
    simp [h] at failed
    simp [readerRead, drain, empty, ready, h, failed]

end GoLean.Compress.Lzw
