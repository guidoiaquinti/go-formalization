namespace GoLean.Compress.Lzw

structure WriterFlow where
  msb : Bool := false
  literalWidth : Nat
  width : Nat
  hi : Nat
  overflow : Nat
  saved : Option Nat := none
  error : String := "ok"
  dictionary : List (Nat × Nat) := []
  attempted : List (Nat × Nat) := []
  failCode : Option Nat := none
  pending : Nat := 0
  bits : Nat := 0
  finalByte : Option Nat := none
  failByte : Bool := false
  flushed : Bool := false
  failFlush : Bool := false

def WriterFlow.fresh (literalWidth : Nat) : WriterFlow :=
  {literalWidth := literalWidth, width := literalWidth + 1,
   hi := 2^literalWidth + 1, overflow := 2^(literalWidth + 1)}

private def clearCode (s : WriterFlow) : Nat := 2^s.literalWidth

private def send (s : WriterFlow) (code : Nat) : String × WriterFlow :=
  let outcome := if s.failCode == some s.attempted.length then "code" else "ok"
  (outcome, {s with attempted := s.attempted ++ [(s.width, code)]})

/-- Go 1.27.0 writer.go:99–119, with code emission supplied by a callback. -/
def writerIncHi (s : WriterFlow) : String × WriterFlow :=
  let next := {s with hi := s.hi + 1}
  let next := if next.hi = next.overflow then
    {next with width := next.width + 1, overflow := next.overflow * 2}
    else next
  if next.hi != 4095 then ("ok", next)
  else
    let clear := clearCode s
    let (outcome, sent) := send next clear
    if outcome != "ok" then (outcome, sent)
    else ("outOfCodes", { sent with
      width := s.literalWidth + 1
      hi := clear + 1
      overflow := clear * 2
      dictionary := [] })

private def writeLoop (s : WriterFlow) (code : Nat) : List Nat → String × WriterFlow
  | [] => ("ok", {s with saved := some code})
  | literal :: more =>
    let key := code * 256 + literal
    match s.dictionary.lookup key with
    | some found => writeLoop s found more
    | none =>
      let (outcome, sent) := send s code
      if outcome != "ok" then (outcome, {sent with error := outcome})
      else
        let (incremented, next) := writerIncHi sent
        if incremented == "outOfCodes" then writeLoop next literal more
        else if incremented != "ok" then (incremented, {next with error := incremented})
        else writeLoop {next with dictionary := (key, next.hi) :: next.dictionary} literal more

/-- Go 1.27.0 writer.go:122–196. Logical dictionary entries stand in for
open-addressed slots, and the callback records code and width. -/
def writerWrite (s : WriterFlow) (input : List Nat) : Nat × String × WriterFlow :=
  if s.error != "ok" then (0, s.error, s)
  else match input with
    | [] => (0, "ok", s)
    | first :: rest =>
      if input.any (fun n => n ≥ clearCode s) then
        (0, "literal", {s with error := "literal"})
      else
        let (outcome, next) := match s.saved with
          | some saved => writeLoop s saved input
          | none =>
            let (initial, sent) := send s (clearCode s)
            if initial != "ok" then (initial, sent)
            else writeLoop sent first rest
        (if outcome == "ok" then input.length else 0, outcome, next)

private def finishClose (s : WriterFlow) : String × WriterFlow :=
  let (outcome, sent) := send s (clearCode s + 1)
  if outcome != "ok" then (outcome, sent)
  else
    let next := if sent.pending = 0 then sent
      else
        let bits := if sent.msb then sent.bits / 2^24 else sent.bits
        {sent with bits := bits, finalByte := some (bits % 256)}
    if next.pending != 0 && next.failByte then ("byte", next)
    else (if next.failFlush then "flush" else "ok", {next with flushed := true})

/-- Go 1.27.0 writer.go:200–240. The bit writer callback is modeled separately. -/
def writerClose (s : WriterFlow) : String × WriterFlow :=
  if s.error == "closed" then ("ok", s)
  else if s.error != "ok" then (s.error, s)
  else
    let closed := {s with error := "closed"}
    let code := s.saved.getD (clearCode s)
    let (outcome, sent) := send closed code
    if outcome != "ok" then (outcome, sent)
    else if s.saved.isNone then finishClose sent
    else
      let (incremented, next) := writerIncHi sent
      if incremented == "ok" || incremented == "outOfCodes" then finishClose next
      else (incremented, next)

/-- Before the next overflow or saturation, the code index is the only change. -/
theorem writerIncHi_step (s : WriterFlow) (ordinary : s.hi + 1 ≠ 4095)
    (belowOverflow : s.hi + 1 ≠ s.overflow) :
    writerIncHi s = ("ok", {s with hi := s.hi + 1}) := by
  have notLimit : s.hi ≠ 4094 := by omega
  simp [writerIncHi, notLimit, belowOverflow]

/-- At overflow the next code uses a wider code space. No clear code is sent. -/
theorem writerIncHi_grow (s : WriterFlow) (ordinary : s.hi + 1 ≠ 4095)
    (atOverflow : s.hi + 1 = s.overflow) :
    writerIncHi s = ("ok", {s with
      hi := s.hi + 1, width := s.width + 1, overflow := s.overflow * 2}) := by
  have notLimit : s.overflow ≠ 4095 := atOverflow ▸ ordinary
  simp [writerIncHi, atOverflow, notLimit]

/-- The callback observes the pre-reset width. Its success resets every
code-space field and empties the dictionary. -/
theorem writerIncHi_saturated (s : WriterFlow) (atLimit : s.hi + 1 = 4095)
    (clearSucceeds : s.failCode ≠ some s.attempted.length) :
    writerIncHi s = ("outOfCodes", {s with
      width := s.literalWidth + 1
      hi := 2 ^ s.literalWidth + 1
      overflow := 2 ^ s.literalWidth * 2
      dictionary := []
      attempted := s.attempted ++
        [(if 4095 = s.overflow then s.width + 1 else s.width, 2 ^ s.literalWidth)]}) := by
  by_cases grow : 4095 = s.overflow <;>
    simp [writerIncHi, send, clearCode, atLimit, grow, clearSucceeds]

/-- A rejected clear returns its callback error after logging the attempt and
leaves the dictionary intact. The already-incremented index is retained. -/
theorem writerIncHi_saturatedFailure (s : WriterFlow) (atLimit : s.hi + 1 = 4095)
    (clearFails : s.failCode = some s.attempted.length) :
    writerIncHi s = ("code", {s with
      hi := 4095
      width := if 4095 = s.overflow then s.width + 1 else s.width
      overflow := if 4095 = s.overflow then s.overflow * 2 else s.overflow
      attempted := s.attempted ++
        [(if 4095 = s.overflow then s.width + 1 else s.width, 2 ^ s.literalWidth)]}) := by
  by_cases grow : 4095 = s.overflow <;>
    simp [writerIncHi, send, clearCode, atLimit, grow, clearFails]

theorem writerIncHi_clear (s : WriterFlow) :
    (writerIncHi {s with hi := 4094, failCode := none}).2.dictionary = [] := by
  simp [writerIncHi, send]
  split <;> simp

theorem writerWrite_existingError (s : WriterFlow) (input : List Nat)
    (h : s.error ≠ "ok") : writerWrite s input = (0, s.error, s) := by
  simp [writerWrite, h]

/-- A trace accounts for every literal until the final saved code or the
first callback failure. The opening clear is handled by the caller. -/
private inductive WriteTrace : WriterFlow → Nat → List Nat → String → WriterFlow → Prop
  | done (s : WriterFlow) (code : Nat) :
      WriteTrace s code [] "ok" {s with saved := some code}
  | hit {s : WriterFlow} {code literal found : Nat} {more : List Nat}
      {err : String} {final : WriterFlow}
      (known : s.dictionary.lookup (code * 256 + literal) = some found)
      (rest : WriteTrace s found more err final) :
      WriteTrace s code (literal :: more) err final
  | failedEmission {s : WriterFlow} {code literal : Nat} {more : List Nat}
      (missing : s.dictionary.lookup (code * 256 + literal) = none)
      (failed : s.failCode = some s.attempted.length) :
      WriteTrace s code (literal :: more) "code"
        {s with error := "code", attempted := s.attempted ++ [(s.width, code)]}
  | failedClear {s next : WriterFlow} {code literal : Nat} {more : List Nat}
      {err : String}
      (missing : s.dictionary.lookup (code * 256 + literal) = none)
      (accepted : s.failCode ≠ some s.attempted.length)
      (advance : writerIncHi {s with attempted := s.attempted ++ [(s.width, code)]} =
        (err, next))
      (failed : err ≠ "outOfCodes" ∧ err ≠ "ok") :
      WriteTrace s code (literal :: more) err {next with error := err}
  | reset {s next final : WriterFlow} {code literal : Nat} {more : List Nat}
      {err : String}
      (missing : s.dictionary.lookup (code * 256 + literal) = none)
      (accepted : s.failCode ≠ some s.attempted.length)
      (advance : writerIncHi {s with attempted := s.attempted ++ [(s.width, code)]} =
        ("outOfCodes", next))
      (rest : WriteTrace next literal more err final) :
      WriteTrace s code (literal :: more) err final
  | insert {s next final : WriterFlow} {code literal : Nat} {more : List Nat}
      {err : String}
      (missing : s.dictionary.lookup (code * 256 + literal) = none)
      (accepted : s.failCode ≠ some s.attempted.length)
      (advance : writerIncHi {s with attempted := s.attempted ++ [(s.width, code)]} =
        ("ok", next))
      (rest : WriteTrace {next with
        dictionary := (code * 256 + literal, next.hi) :: next.dictionary} literal more err final) :
      WriteTrace s code (literal :: more) err final

private theorem writeLoop_of_trace {s : WriterFlow} {code : Nat} {input : List Nat}
    {err : String} {final : WriterFlow} (trace : WriteTrace s code input err final) :
    writeLoop s code input = (err, final) := by
  induction trace with
  | done => rfl
  | hit known _ ih => simp [writeLoop, known, ih]
  | failedEmission missing failed => simp [writeLoop, send, missing, failed]
  | failedClear missing accepted advance failed =>
    simp [writeLoop, send, missing, accepted, advance, failed.1, failed.2]
  | reset missing accepted advance _ ih =>
    simp [writeLoop, send, missing, accepted, advance, ih]
  | insert missing accepted advance _ ih =>
    simp [writeLoop, send, missing, accepted, advance, ih]

private theorem writeLoop_trace (s : WriterFlow) (code : Nat) (input : List Nat) :
    WriteTrace s code input (writeLoop s code input).1 (writeLoop s code input).2 := by
  induction input generalizing s code with
  | nil => exact .done s code
  | cons literal more ih =>
    cases known : s.dictionary.lookup (code * 256 + literal) with
    | some found =>
      simpa [writeLoop, known] using WriteTrace.hit known (ih s found)
    | none =>
      by_cases fail : s.failCode = some s.attempted.length
      · simpa [writeLoop, send, known, fail] using
          (WriteTrace.failedEmission (more := more) known fail)
      · let sent := {s with attempted := s.attempted ++ [(s.width, code)]}
        rcases advance : writerIncHi sent with ⟨err, next⟩
        change writerIncHi {s with attempted := s.attempted ++ [(s.width, code)]} = (err, next) at advance
        by_cases exhausted : err = "outOfCodes"
        · subst err
          simpa [writeLoop, send, known, fail, advance] using
            WriteTrace.reset known fail advance (ih next literal)
        · by_cases okay : err = "ok"
          · subst err
            simpa [writeLoop, send, known, fail, advance] using
              WriteTrace.insert known fail advance (ih _ literal)
          · simpa [writeLoop, send, known, fail, advance, exhausted, okay]
              using (WriteTrace.failedClear (more := more) known fail advance ⟨exhausted, okay⟩)

/-- The saved-code branch runs the trace on the entire input; the first-write
branch emits a clear before the trace and leaves its error nonsticky. -/
theorem writerWrite_spec (s : WriterFlow) (input : List Nat) (n : Nat)
    (err : String) (final : WriterFlow) :
    writerWrite s input = (n, err, final) ↔
      if s.error ≠ "ok" then n = 0 ∧ err = s.error ∧ final = s
      else match input with
      | [] => n = 0 ∧ err = "ok" ∧ final = s
      | first :: rest =>
        if input.any (fun literal => literal ≥ 2^s.literalWidth) then
          n = 0 ∧ err = "literal" ∧ final = {s with error := "literal"}
        else
          let cleared := {s with attempted := s.attempted ++ [(s.width, 2^s.literalWidth)]}
          match s.saved with
          | some saved =>
            n = (if err = "ok" then input.length else 0) ∧ WriteTrace s saved input err final
          | none =>
            if s.failCode = some s.attempted.length then
              n = 0 ∧ err = "code" ∧ final = cleared
            else
              n = (if err = "ok" then input.length else 0) ∧ WriteTrace cleared first rest err final := by
  have traceResult (start : WriterFlow) (code len : Nat) (bytes : List Nat) :
      (let (outcome, next) := writeLoop start code bytes
       (if outcome == "ok" then len else 0, outcome, next)) = (n, err, final) ↔
      n = (if err = "ok" then len else 0) ∧ WriteTrace start code bytes err final := by
    constructor
    · cases result : writeLoop start code bytes with
      | mk outcome next =>
        simp only [Prod.mk.injEq, beq_iff_eq]
        rintro ⟨count, rfl, rfl⟩
        exact ⟨count.symm, by simpa [result] using writeLoop_trace start code bytes⟩
    · rintro ⟨rfl, trace⟩
      simp [writeLoop_of_trace trace]
  by_cases good : s.error = "ok"
  · cases input with
    | nil =>
      simp [writerWrite, good]
      constructor <;> rintro ⟨rfl, rfl, rfl⟩ <;> simp
    | cons first rest =>
      by_cases bad : (first :: rest).any (fun literal => literal ≥ 2^s.literalWidth)
      · simp [writerWrite, good, clearCode, bad]
        constructor <;> rintro ⟨rfl, rfl, rfl⟩ <;> simp
      · cases saved : s.saved with
        | some code =>
          simpa [writerWrite, good, clearCode, bad, saved] using
            traceResult s code (first :: rest).length (first :: rest)
        | none =>
          by_cases fail : s.failCode = some s.attempted.length
          · simp [writerWrite, good, clearCode, bad, saved, send, fail]
            constructor <;> rintro ⟨rfl, rfl, rfl⟩ <;> simp
          · simpa [writerWrite, good, clearCode, bad, saved, send, fail] using traceResult
              {s with attempted := s.attempted ++ [(s.width, 2^s.literalWidth)]}
              first (first :: rest).length rest
  · simp [writerWrite, good]
    constructor <;> rintro ⟨rfl, rfl, rfl⟩ <;> simp

theorem writerClose_closed (s : WriterFlow) :
    writerClose {s with error := "closed"} = ("ok", {s with error := "closed"}) := rfl

private def closeTailSpec (s : WriterFlow) : String × WriterFlow :=
  let clear := 2 ^ s.literalWidth
  let eof := {s with attempted := s.attempted ++ [(s.width, clear + 1)]}
  if s.failCode = some s.attempted.length then ("code", eof)
  else
    let tailBits := if s.msb then s.bits / 2^24 else s.bits
    let tail := {eof with bits := tailBits, finalByte := some (tailBits % 256)}
    if s.pending = 0 then
      ((if s.failFlush then "flush" else "ok"), {eof with flushed := true})
    else if s.failByte then ("byte", tail)
    else ((if s.failFlush then "flush" else "ok"), {tail with flushed := true})

private theorem finishClose_spec (s : WriterFlow) :
    finishClose s = closeTailSpec s := by
  by_cases code : s.failCode = some s.attempted.length
  · simp [finishClose, closeTailSpec, send, clearCode, code]
  · by_cases pending : s.pending = 0
    · simp [finishClose, closeTailSpec, send, clearCode, code, pending]
    · simp [finishClose, closeTailSpec, send, clearCode, code, pending]

/-- A prior failure leaves all observable state untouched. Closure itself
is idempotent and reports success. -/
theorem writerClose_priorError (s : WriterFlow) (failed : s.error ≠ "ok") :
    writerClose s = ((if s.error = "closed" then "ok" else s.error), s) := by
  by_cases closed : s.error = "closed" <;> simp [writerClose, closed, failed]

/-- Closing first marks the writer closed and then attempts the saved
code, or the starting clear code when no write saved one. A successful
saved-code attempt advances the dictionary width before the tail sequence.
Each failing step preserves the state reached at that step. -/
theorem writerClose_ready (s : WriterFlow) (ready : s.error = "ok") :
    writerClose s =
      let first := s.saved.getD (2 ^ s.literalWidth)
      let sent := {s with error := "closed", attempted := s.attempted ++ [(s.width, first)]}
      if s.failCode = some s.attempted.length then ("code", sent)
      else match s.saved with
        | none => closeTailSpec sent
        | some _ =>
          let (result, next) := writerIncHi sent
          if result = "ok" ∨ result = "outOfCodes" then closeTailSpec next
          else (result, next) := by
  cases saved : s.saved <;> by_cases code : s.failCode = some s.attempted.length <;>
    simp [writerClose, ready, saved, send, clearCode, code, finishClose_spec]


theorem writerWrite_defersMatchedCode :
    let (n, err, next) := writerWrite (WriterFlow.fresh 2) [1, 2, 1, 2]
    n = 4 ∧ err = "ok" ∧ next.saved = some 6 ∧
      next.attempted = [(3, 4), (3, 1), (3, 2)] :=
  by decide

theorem writerClose_growsBeforeEof :
    let written := (writerWrite (WriterFlow.fresh 2) [1, 2, 1, 2]).2.2
    let (err, next) := writerClose written
    err = "ok" ∧ next.error = "closed" ∧ next.flushed = true ∧
      next.attempted = [(3, 4), (3, 1), (3, 2), (3, 6), (4, 5)] :=
  by decide

theorem writerIncHi_clearFailure :
    let start := { WriterFlow.fresh 2 with
      hi := 4094, width := 12, overflow := 4096,
      dictionary := [(18, 4094)], failCode := some 0 }
    let (err, next) := writerIncHi start
    err = "code" ∧ next.hi = 4095 ∧ next.width = 12 ∧
      next.dictionary = start.dictionary ∧ next.attempted = [(12, 4)] :=
  by decide

end GoLean.Compress.Lzw
