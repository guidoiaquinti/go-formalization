namespace GoLean.Image.Jpeg

/-- Buffered input for Go 1.27.0 image/jpeg/reader.go:157–251, with a
finite bytes.Reader. The active prefix stands for buf[:j]. -/
structure ByteInput where
  buffer : Array Nat
  cursor : Nat
  unreadable : Nat
  remaining : List Nat

inductive ByteError where
  | shortInput | missingStuffing | unreadBuffer
  deriving BEq, DecidableEq

def fill (s : ByteInput) : Option ByteError × ByteInput :=
  if s.cursor != s.buffer.size then (some .unreadBuffer, s)
  else
    let retained := s.buffer.extract (s.buffer.size - 2) s.buffer.size
    let room := 4096 - retained.size
    let next := { s with buffer := retained ++ (s.remaining.take room).toArray,
                         cursor := retained.size, remaining := s.remaining.drop room }
    (if s.remaining.isEmpty then some .shortInput else none, next)

def readByte (s : ByteInput) : Except ByteError Nat × ByteInput :=
  let (err, filled) := if s.cursor == s.buffer.size then fill s else (none, s)
  match err with
  | some e => (.error e, filled)
  | none => (.ok filled.buffer[filled.cursor]!,
             { filled with cursor := filled.cursor + 1, unreadable := 0 })

def readByteStuffedByte (s : ByteInput) : Except ByteError Nat × ByteInput :=
  if s.cursor + 2 ≤ s.buffer.size then
    let byte := s.buffer[s.cursor]!
    let next := { s with cursor := s.cursor + 1, unreadable := 1 }
    if byte != 255 then (.ok byte, next)
    else if s.buffer[s.cursor + 1]! != 0 then (.error .missingStuffing, next)
    else (.ok 255, { next with cursor := next.cursor + 1, unreadable := 2 })
  else
    let (result, next) := readByte { s with unreadable := 0 }
    match result with
    | .error e => (.error e, next)
    | .ok byte =>
      let next := { next with unreadable := 1 }
      if byte != 255 then (.ok byte, next)
      else
        let (second, after) := readByte next
        match second with
        | .error e => (.error e, after)
        | .ok byte =>
          (if byte == 0 then .ok 255 else .error .missingStuffing,
           { after with unreadable := 2 })

theorem fill_retainsTwoAtEOF (s : ByteInput)
    (exhausted : s.cursor = s.buffer.size) (empty : s.remaining = []) :
    (fill s).2.buffer = s.buffer.extract (s.buffer.size - 2) s.buffer.size := by
  simp [fill, exhausted, empty]

theorem readByte_buffered (s : ByteInput) (available : s.cursor < s.buffer.size) :
    (readByte s).2.cursor = s.cursor + 1 ∧ (readByte s).2.unreadable = 0 := by
  simp [readByte, Nat.ne_of_lt available]

theorem readByteStuffedByte_pair :
    (readByteStuffedByte ⟨#[255, 0], 0, 0, []⟩).1 = .ok 255 ∧
    (readByteStuffedByte ⟨#[255, 0], 0, 0, []⟩).2.cursor = 2 := ⟨rfl, rfl⟩

end GoLean.Image.Jpeg
