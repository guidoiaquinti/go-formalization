namespace GoLean.Compress.Lzw

structure WriterState where
  sink : Nat := 0
  order : Int := 0
  implementation : Nat := 0
  literalWidth : Nat := 0
  width : Nat := 0
  bits : Nat := 0
  buffered : Nat := 0
  hi : Nat := 0
  overflow : Nat := 0
  saved : Nat := 0
  error : String := "ok"
  dictionaryMarker : Nat := 0

def writerInit (state : WriterState) (sink : Nat) (order width : Int) : WriterState :=
  if order != 0 && order != 1 then {state with error := "lzw: unknown order"}
  else
    let selected := {state with implementation := order.toNat + 1}
    if width < 2 || width > 8 then
      {selected with error := s!"lzw: litWidth {width} out of range"}
    else
      let lw := width.toNat
      { selected with
        sink := sink
        order := order
        literalWidth := lw
        width := lw + 1
        hi := 2^lw + 1
        overflow := 2^(lw+1)
        saved := 2^32 - 1 }

def newWriter (sink : Nat) (order width : Int) : WriterState :=
  writerInit {} sink order width

def writerReset (sink : Nat) (order width : Int) : WriterState :=
  writerInit {} sink order width

structure PackedCode where
  bits : Nat
  buffered : Nat
  attempted : List Nat
  failed : Bool

private def word (n : Nat) : Nat := n % (2^32)

private def emit (msb : Bool) (attemptsLeft : Nat) (bits buffered : Nat) :
    Nat → PackedCode
  | 0 => ⟨bits, buffered, [], false⟩
  | fuel + 1 =>
    if buffered < 8 then ⟨bits, buffered, [], false⟩
    else
      let byte := (if msb then bits / 2^24 else bits) % 256
      if attemptsLeft = 0 then ⟨bits, buffered, [byte], true⟩
      else
        let result := emit msb (attemptsLeft - 1)
          (if msb then word (bits * 256) else bits / 256) (buffered - 8) fuel
        {result with attempted := byte :: result.attempted}

def writerWriteLSB (bits buffered width code attemptsLeft : Nat) : PackedCode :=
  emit false attemptsLeft (word (bits ||| (code * 2^buffered))) (buffered + width)
    ((buffered + width) / 8)

def writerWriteMSB (bits buffered width code attemptsLeft : Nat) : PackedCode :=
  emit true attemptsLeft (word (bits ||| (code * 2^(32-width-buffered)))) (buffered + width)
    ((buffered + width) / 8)

/-- A canonical writer has at most seven pending bits and appends at most
twelve. This specification lists all possible byte attempts and records
the residual buffer before the first failed attempt. -/
private def packedCodeSpec (msb : Bool) (attemptsLeft bits buffered : Nat) : PackedCode :=
  let first := (if msb then bits / 2^24 else bits) % 256
  let shifted := if msb then word (bits * 256) else bits / 256
  let second := (if msb then shifted / 2^24 else shifted) % 256
  let shiftedTwice := if msb then word (shifted * 256) else shifted / 256
  if buffered < 8 then ⟨bits, buffered, [], false⟩
  else if attemptsLeft = 0 then ⟨bits, buffered, [first], true⟩
  else if buffered < 16 then ⟨shifted, buffered - 8, [first], false⟩
  else if attemptsLeft = 1 then ⟨shifted, buffered - 8, [first, second], true⟩
  else ⟨shiftedTwice, buffered - 16, [first, second], false⟩

private theorem emit_spec (msb : Bool) (attemptsLeft bits buffered : Nat)
    (bounded : buffered ≤ 19) :
    emit msb attemptsLeft bits buffered (buffered / 8) =
      packedCodeSpec msb attemptsLeft bits buffered := by
  by_cases small : buffered < 8
  · have fuel : buffered / 8 = 0 := by omega
    simp [fuel, emit, packedCodeSpec, small]
  · by_cases medium : buffered < 16
    · have fuel : buffered / 8 = 1 := by omega
      cases attemptsLeft <;> simp [fuel, emit, packedCodeSpec, small, medium]
    · have fuel : buffered / 8 = 2 := by omega
      have enough : ¬ buffered - 8 < 8 := by omega
      cases attemptsLeft with
      | zero => simp [fuel, emit, packedCodeSpec, small]
      | succ attemptsLeft =>
        cases attemptsLeft <;>
          simp [fuel, emit, packedCodeSpec, small, medium, enough, Nat.sub_sub]

theorem writerWriteLSB_spec (bits buffered width code attemptsLeft : Nat)
    (pending : buffered ≤ 7) (codeWidth : width ≤ 12) :
    writerWriteLSB bits buffered width code attemptsLeft =
      packedCodeSpec false attemptsLeft
        (word (bits ||| (code * 2^buffered))) (buffered + width) :=
  emit_spec false _ _ _ (by omega)

theorem writerWriteMSB_spec (bits buffered width code attemptsLeft : Nat)
    (pending : buffered ≤ 7) (codeWidth : width ≤ 12) :
    writerWriteMSB bits buffered width code attemptsLeft =
      packedCodeSpec true attemptsLeft
        (word (bits ||| (code * 2^(32-width-buffered)))) (buffered + width) :=
  emit_spec true _ _ _ (by omega)

theorem writerInit_unknown (s : WriterState) (sink : Nat) (width : Int) :
    writerInit s sink 2 width = {s with error := "lzw: unknown order"} := rfl

theorem newWriter_lsb2 (sink : Nat) : (newWriter sink 0 2).width = 3 := rfl

theorem writerReset_dictionary (sink : Nat) (order width : Int) :
    (writerReset sink order width).dictionaryMarker = 0 := by
  simp only [writerReset, writerInit]
  split <;> try rfl
  split <;> rfl

theorem writerWriteLSB_byte :
    (writerWriteLSB 0 0 8 165 1).attempted = [165] := rfl

theorem writerWriteMSB_errorKeepsPending :
    writerWriteMSB 0 0 8 165 0 = ⟨165 * 2^24, 8, [165], true⟩ := rfl


theorem writerInit_valid (s : WriterState) (sink : Nat) (order width : Int)
    (ord : order = 0 ∨ order = 1) (lo : 2 ≤ width) (hi : width ≤ 8) :
    writerInit s sink order width =
      { s with
        implementation := order.toNat + 1, sink := sink, order := order,
        literalWidth := width.toNat, width := width.toNat + 1,
        hi := 2^width.toNat + 1, overflow := 2^(width.toNat+1), saved := 2^32 - 1 } := by
  rcases ord with h | h <;> subst order <;>
    simp [writerInit, Int.not_lt.mpr lo, Int.not_lt.mpr hi]

theorem writerInit_invalidWidth (s : WriterState) (sink : Nat) (order width : Int)
    (ord : order = 0 ∨ order = 1) (bad : width < 2 ∨ 8 < width) :
    writerInit s sink order width =
      { s with
        implementation := order.toNat + 1,
        error := s!"lzw: litWidth {width} out of range" } := by
  rcases ord with h | h <;> subst order <;> rcases bad with h | h <;>
    simp [writerInit, h]

theorem newWriter_configured (sink : Nat) (order width : Int)
    (ord : order = 0 ∨ order = 1) (lo : 2 ≤ width) (hi : width ≤ 8) :
    newWriter sink order width =
      { implementation := order.toNat + 1, sink := sink, order := order,
        literalWidth := width.toNat, width := width.toNat + 1,
        hi := 2^width.toNat + 1, overflow := 2^(width.toNat+1), saved := 2^32 - 1 } :=
  writerInit_valid {} sink order width ord lo hi

theorem writerReset_fresh (sink : Nat) (order width : Int) :
    writerReset sink order width = newWriter sink order width := rfl

theorem writerWriteLSB_secondByteFailure :
    writerWriteLSB 0x15 5 12 0xabc 1 = ⟨0x157, 9, [0x95, 0x57], true⟩ := rfl

theorem writerWriteMSB_secondByteFailure :
    writerWriteMSB (0x15 * 2^27) 5 12 0xabc 1 = ⟨0x5e000000, 9, [0xad, 0x5e], true⟩ := rfl

end GoLean.Compress.Lzw
