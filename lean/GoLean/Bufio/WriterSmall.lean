import GoLean.Unicode.Utf8.AppendRune

namespace GoLean.Bufio

structure SmallWriter where
  size : Nat
  data : List Nat
  error : Nat
  plans : List Nat
  stringWriter : Bool
  calls : List (Bool × List Nat)

/-- Go 1.27.0 src/bufio/bufio.go:665–667. Model the empty view's
offset, length and capacity for a buffer whose length equals its capacity. -/
def writerAvailableBuffer (s : SmallWriter) : Nat × Nat × Nat :=
  (s.data.length, 0, s.size - s.data.length)

theorem writerAvailableBuffer_length (s : SmallWriter) : (writerAvailableBuffer s).2.1 = 0 := rfl

def remaining (s : SmallWriter) : Nat := s.size - s.data.length

def callWriter (s : SmallWriter) (stringCall : Bool) (data : List Nat) :
    SmallWriter × Nat × Nat :=
  let plan := s.plans.headD 0
  let response := match plan with
    | 1 => (max 1 (data.length / 2), 0)
    | 2 => (data.length / 2, 1)
    | 3 => (data.length, 1)
    | 4 => (0, 1)
    | _ => (data.length, 0)
  ({s with plans := s.plans.drop 1, calls := s.calls ++ [(stringCall, data)]}, response)

/-- Go 1.27.0 src/bufio/bufio.go:635–656. A short Write without an error
becomes ErrShortWrite. On failure retain exactly the unacknowledged bytes. -/
def writerFlush (s : SmallWriter) : SmallWriter :=
  if s.error ≠ 0 || s.data.isEmpty then s
  else
    let (next, count, err) := callWriter s false s.data
    let err := if err = 0 && count < s.data.length then 2 else err
    {next with data := s.data.drop count, error := err}

theorem writerFlush_sticky (s : SmallWriter) (sticky : s.error ≠ 0) : writerFlush s = s := by
  simp [writerFlush, sticky]

/-- Go 1.27.0 src/bufio/bufio.go:701–711, for positive buffer sizes. -/
def writerWriteByte (s : SmallWriter) (value : Nat) : SmallWriter :=
  if s.error ≠ 0 then s
  else
    let next := if remaining s = 0 then writerFlush s else s
    if next.error ≠ 0 then next else {next with data := next.data ++ [value]}

theorem writerWriteByte_sticky (s : SmallWriter) (value : Nat) (sticky : s.error ≠ 0) :
    writerWriteByte s value = s := by
  simp [writerWriteByte, sticky]

def writeStringSmall (s : SmallWriter) (bytes : List Nat) (count : Nat) :
    Nat → Nat × SmallWriter
  | 0 => (count, s)
  | fuel + 1 =>
    if s.error ≠ 0 then (count, s)
    else if bytes.length ≤ remaining s then (count + bytes.length, {s with data := s.data ++ bytes})
    else if s.data.isEmpty && s.stringWriter then
      let (next, n, err) := callWriter s true bytes
      writeStringSmall {next with error := err} (bytes.drop n) (count + n) fuel
    else
      let n := remaining s
      let next := writerFlush {s with data := s.data ++ bytes.take n}
      writeStringSmall next (bytes.drop n) (count + n) fuel

/-- Go 1.27.0 src/bufio/bufio.go:715–741,747–775. Small buffers use
WriteString, including the optional StringWriter path. Fuel covers a
single encoding of at most four bytes with a positive buffer and progress. -/
def writerWriteRune (s : SmallWriter) (rune : Int) : Nat × SmallWriter :=
  if 0 ≤ rune ∧ rune < 128 then
    let next := writerWriteByte s rune.toNat
    (if next.error = 0 then 1 else 0, next)
  else if s.error ≠ 0 then (0, s)
  else
    let next := if remaining s < 4 then writerFlush s else s
    if next.error ≠ 0 then (0, next)
    else
      let encoded := GoLean.Unicode.Utf8.appendRune [] rune
      if remaining next < 4 then writeStringSmall next encoded 0 8
      else (encoded.length, {next with data := next.data ++ encoded})

theorem writerWriteRune_ascii (s : SmallWriter) (rune : Int) (ascii : 0 ≤ rune ∧ rune < 128) :
    (writerWriteRune s rune).2 = writerWriteByte s rune.toNat := by
  simp [writerWriteRune, ascii]

end GoLean.Bufio
