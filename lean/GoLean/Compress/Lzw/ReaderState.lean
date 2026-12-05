namespace GoLean.Compress.Lzw

structure ReaderState where
  source : Nat := 0
  implementation : Nat := 0
  literalWidth : Nat := 0
  width : Nat := 0
  bits : Nat := 0
  buffered : Nat := 0
  clear : Nat := 0
  eof : Nat := 0
  hi : Nat := 0
  overflow : Nat := 0
  last : Nat := 0
  error : String := "ok"
  prefixMarker : Nat := 0
  suffixMarker : Nat := 0
  outputMarker : Nat := 0
  outputIndex : Nat := 0
  unread : Nat := 0

def readerInit (state : ReaderState) (source : Nat) (order width : Int) : ReaderState :=
  if order != 0 && order != 1 then {state with error := "lzw: unknown order"}
  else
    let selected := {state with implementation := order.toNat + 1}
    if width < 2 || width > 8 then
      {selected with error := s!"lzw: litWidth {width} out of range"}
    else
      let lw := width.toNat
      { selected with
        source := source
        literalWidth := lw
        width := lw + 1
        clear := 2^lw
        eof := 2^lw + 1
        hi := 2^lw + 1
        overflow := 2^(lw+1)
        last := 65535 }

def newReader (source : Nat) (order width : Int) : ReaderState :=
  readerInit {} source order width

def readerReset (source : Nat) (order width : Int) : ReaderState :=
  readerInit {} source order width

def readerClose (state : ReaderState) : ReaderState :=
  {state with error := "lzw: reader/writer is closed"}

structure CodeRead where
  code : Nat
  bits : Nat
  buffered : Nat
  attempts : Nat
  failed : Bool

private def word (n : Nat) : Nat := n % (2^32)

private def extract (msb : Bool) (width bits buffered : Nat) (source : List Nat) : CodeRead :=
  if buffered ≥ width then
    let code := if msb then bits / 2^(32-width) else bits % 2^width
    let rest := if msb then word (bits * 2^width) else bits / 2^width
    ⟨code, rest, buffered - width, 0, false⟩
  else match source with
    | [] => ⟨0, bits, buffered, 1, true⟩
    | byte :: more =>
      let shift := if msb then 24 - buffered else buffered
      let result := extract msb width (word (bits ||| (byte * 2^shift))) (buffered + 8) more
      {result with attempts := result.attempts + 1}

def readerReadLSB (bits buffered width : Nat) (source : List Nat) : CodeRead :=
  extract false width bits buffered source

def readerReadMSB (bits buffered width : Nat) (source : List Nat) : CodeRead :=
  extract true width bits buffered source

private def appendByte (msb : Bool) (bits buffered byte : Nat) : Nat :=
  word (bits ||| (byte * 2^(if msb then 24 - buffered else buffered)))

private def completeCode (msb : Bool) (width bits buffered attempts : Nat) : CodeRead :=
  if msb then
    ⟨bits / 2^(32-width), word (bits * 2^width), buffered - width, attempts, false⟩
  else
    ⟨bits % 2^width, bits / 2^width, buffered - width, attempts, false⟩

/-- At the supported widths a code is resolved with at most two successful
byte reads. An unsuccessful read returns before changing the accumulator
or consuming any of the accumulated bits. -/
private def codeReadSpec (msb : Bool) (width bits buffered : Nat) (source : List Nat) : CodeRead :=
  if width ≤ buffered then completeCode msb width bits buffered 0
  else
    match source with
    | [] => ⟨0, bits, buffered, 1, true⟩
    | first :: more =>
      let firstBits := appendByte msb bits buffered first
      if width ≤ buffered + 8 then completeCode msb width firstBits (buffered + 8) 1
      else
        match more with
        | [] => ⟨0, firstBits, buffered + 8, 2, true⟩
        | second :: _ =>
          let secondBits := appendByte msb firstBits (buffered + 8) second
          completeCode msb width secondBits (buffered + 16) 2

private theorem extract_complete (msb : Bool) (width bits buffered : Nat) (source : List Nat)
    (ready : width ≤ buffered) :
    extract msb width bits buffered source = completeCode msb width bits buffered 0 := by
  rw [extract.eq_def, ite_eq_left ready]
  cases msb <;> rfl

private theorem extract_spec (msb : Bool) (width bits buffered : Nat) (source : List Nat)
    (codeWidth : width ≤ 12) :
    extract msb width bits buffered source = codeReadSpec msb width bits buffered source := by
  by_cases already : width ≤ buffered
  · rw [extract_complete msb width bits buffered source already]
    simp [codeReadSpec, already]
  · cases source with
    | nil => simp [extract, codeReadSpec, already]
    | cons first more =>
      by_cases oneByte : width ≤ buffered + 8
      · cases msb <;> simp [extract, codeReadSpec, completeCode, appendByte, already, oneByte, extract_complete]
      · cases more with
        | nil => simp [extract, codeReadSpec, appendByte, already, oneByte]
        | cons second tail =>
          have twoBytes : width ≤ buffered + 16 := by omega
          cases msb <;>
            simp [extract, codeReadSpec, completeCode, appendByte, already, oneByte,
              extract_complete, twoBytes, Nat.add_assoc]

theorem readerReadLSB_spec (bits buffered width : Nat) (source : List Nat)
    (codeWidth : width ≤ 12) :
    readerReadLSB bits buffered width source = codeReadSpec false width bits buffered source :=
  extract_spec false width bits buffered source codeWidth

theorem readerReadMSB_spec (bits buffered width : Nat) (source : List Nat)
    (codeWidth : width ≤ 12) :
    readerReadMSB bits buffered width source = codeReadSpec true width bits buffered source :=
  extract_spec true width bits buffered source codeWidth

theorem readerInit_unknown (s : ReaderState) (source : Nat) (width : Int) :
    readerInit s source 2 width = {s with error := "lzw: unknown order"} := rfl
theorem newReader_lsb2 (source : Nat) : (newReader source 0 2).clear = 4 := rfl
theorem readerReset_unread (source : Nat) (order width : Int) :
    (readerReset source order width).unread = 0 := by
  simp only [readerReset, readerInit]
  split <;> try rfl
  split <;> rfl
theorem readerClose_preservesUnread (state : ReaderState) :
    (readerClose state).unread = state.unread ∧
      (readerClose state).error = "lzw: reader/writer is closed" := ⟨rfl, rfl⟩
theorem readerReadLSB_byte :
    readerReadLSB 0 0 8 [165] = ⟨165, 0, 0, 1, false⟩ := rfl
theorem readerReadMSB_partial :
    readerReadMSB 0 0 9 [165] = ⟨0, 165 * 2^24, 8, 2, true⟩ := rfl


theorem readerInit_valid (s : ReaderState) (source : Nat) (order width : Int)
    (ord : order = 0 ∨ order = 1) (lo : 2 ≤ width) (hi : width ≤ 8) :
    readerInit s source order width =
      { s with
        implementation := order.toNat + 1, source := source,
        literalWidth := width.toNat, width := width.toNat + 1,
        clear := 2^width.toNat, eof := 2^width.toNat + 1, hi := 2^width.toNat + 1,
        overflow := 2^(width.toNat+1), last := 65535 } := by
  rcases ord with h | h <;> subst order <;>
    simp [readerInit, Int.not_lt.mpr lo, Int.not_lt.mpr hi]

theorem readerInit_invalidWidth (s : ReaderState) (source : Nat) (order width : Int)
    (ord : order = 0 ∨ order = 1) (bad : width < 2 ∨ 8 < width) :
    readerInit s source order width =
      { s with
        implementation := order.toNat + 1,
        error := s!"lzw: litWidth {width} out of range" } := by
  rcases ord with h | h <;> subst order <;> rcases bad with h | h <;>
    simp [readerInit, h]

theorem newReader_configured (source : Nat) (order width : Int)
    (ord : order = 0 ∨ order = 1) (lo : 2 ≤ width) (hi : width ≤ 8) :
    newReader source order width =
      { implementation := order.toNat + 1, source := source,
        literalWidth := width.toNat, width := width.toNat + 1,
        clear := 2^width.toNat, eof := 2^width.toNat + 1, hi := 2^width.toNat + 1,
        overflow := 2^(width.toNat+1), last := 65535 } :=
  readerInit_valid {} source order width ord lo hi

theorem readerReset_fresh (source : Nat) (order width : Int) :
    readerReset source order width = newReader source order width := rfl

theorem readerReadLSB_partial : readerReadLSB 0 0 9 [0xa5] = ⟨0, 0xa5, 8, 2, true⟩ := rfl

theorem readerReadLSB_crossByte :
    readerReadLSB 0 0 9 [0xa5, 0x81] = ⟨0x1a5, 0x40, 7, 2, false⟩ := rfl

theorem readerReadMSB_crossByte :
    readerReadMSB 0 0 9 [0xa5, 0x81] = ⟨0x14b, 0x02000000, 7, 2, false⟩ := rfl

end GoLean.Compress.Lzw
