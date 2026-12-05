import GoLean.Encoding.Hex.Encoding
import GoLean.Encoding.Hex.Decoding

namespace GoLean.Encoding.Hex

structure EncoderObject where
  delegate : Nat
  error : Nat
  buffer : List Nat
  deriving Inhabited

structure EncoderHeap where
  objects : List EncoderObject
  calls : List Nat

/-- Abstract allocation uses the next vacant slot. Constructing the
encoder leaves the writer-call trace unchanged.
Go 1.27.0, src/encoding/hex/hex.go:165–175. -/
def newEncoder (delegate : Nat) (heap : EncoderHeap) : Nat × EncoderHeap :=
  let object : EncoderObject := ⟨delegate, 0, List.replicate 1024 0⟩
  (heap.objects.length, {heap with objects := heap.objects ++ [object]})

/-- Go 1.27.0, src/encoding/hex/hex.go:193–204. -/
def newDecoder (delegate : Nat) : Nat × Nat × Option (List Nat) × List Nat :=
  (delegate, 0, none, List.replicate 1024 0)

/-- Scripted writer count and error modes. Codes 0–3 stand for nil, EOF,
unexpected EOF, and a distinct test error. -/
structure WriterScript where
  countMode : Nat
  errorAt : Nat
  error : Nat

private def writerReply (s : WriterScript) (call size : Nat) : Nat × Nat :=
  (match s.countMode with
   | 0 => size
   | 1 => size - 1
   | _ => size / 2,
   if call = s.errorAt then s.error else 0)

structure EncoderStep where
  count : Nat
  error : Nat
  writes : List (List Nat)

private def writeLoop (script : WriterScript) :
    Nat → Nat → Nat → List Nat → EncoderStep
  | 0, _, err, _ => ⟨0, err, []⟩
  | fuel + 1, call, err, src =>
    if src.isEmpty || err != 0 then ⟨0, err, []⟩
    else
      let chunk := encodeToString (src.take 512)
      let (written, nextError) := writerReply script call chunk.length
      let next := writeLoop script fuel (call + 1) nextError (src.drop 512)
      ⟨written / 2 + next.count, next.error, chunk :: next.writes⟩

/-- Go 1.27.0, src/encoding/hex/hex.go:177–191. Counts are rounded per
delegated write, and a short successful write does not retry the chunk. -/
def encoderWrite (script : WriterScript) (sticky : Nat) (src : List Nat) : EncoderStep :=
  writeLoop script src.length 1 sticky src

/-- The trace consumes the entire source chunk after any successful
delegate reply, even if the delegate credited fewer than its bytes. -/
private inductive EncoderTrace (script : WriterScript) :
    Nat → Nat → List Nat → EncoderStep → Prop
  | stop (call err : Nat) (src : List Nat) (stopped : src = [] ∨ err ≠ 0) :
      EncoderTrace script call err src ⟨0, err, []⟩
  | send (call : Nat) (src : List Nat) (nonempty : src ≠ []) (next : EncoderStep)
      (tail : EncoderTrace script (call + 1)
        (writerReply script call (encodeToString (src.take 512)).length).2
        (src.drop 512) next) :
      EncoderTrace script call 0 src
        ⟨(writerReply script call (encodeToString (src.take 512)).length).1 / 2 + next.count,
          next.error, encodeToString (src.take 512) :: next.writes⟩

private theorem writeLoop_trace (script : WriterScript) (fuel call err : Nat) (src : List Nat)
    (enough : src.length ≤ fuel) :
    EncoderTrace script call err src (writeLoop script fuel call err src) := by
  induction fuel generalizing call err src with
  | zero =>
    have empty : src = [] := List.length_eq_zero_iff.mp (by omega)
    simp only [empty, writeLoop]
    exact .stop _ _ _ (Or.inl rfl)
  | succ fuel ih =>
    cases src with
    | nil =>
      simp only [writeLoop, List.isEmpty_nil, Bool.true_or, ↓reduceIte]
      exact .stop _ _ _ (Or.inl rfl)
    | cons byte src =>
      by_cases good : err = 0
      · subst err
        have tailEnough : ((byte :: src).drop 512).length ≤ fuel := by
          simp only [List.length_drop, List.length_cons] at enough ⊢
          omega
        simpa [writeLoop] using
          EncoderTrace.send call (byte :: src) (List.cons_ne_nil _ _) _
            (ih _ _ _ tailEnough)
      · simp [writeLoop, good]
        exact .stop _ _ _ (Or.inr good)

private theorem writeLoop_of_trace (script : WriterScript) (call err : Nat)
    (src : List Nat) (result : EncoderStep) (trace : EncoderTrace script call err src result) :
    ∀ fuel, src.length ≤ fuel → writeLoop script fuel call err src = result := by
  induction trace with
  | stop call err src stopped =>
    intro fuel enough
    cases fuel <;> rcases stopped with empty | failed
    all_goals simp_all [writeLoop]
  | send call src nonempty next _ ih =>
    intro fuel enough
    cases src with
    | nil => exact False.elim (nonempty rfl)
    | cons byte src =>
      cases fuel with
      | zero => simp at enough
      | succ fuel =>
        have tailEnough : ((byte :: src).drop 512).length ≤ fuel := by
          simp only [List.length_drop, List.length_cons] at enough ⊢
          omega
        have resolved := ih _ tailEnough
        simp at resolved
        simp [writeLoop, resolved]

theorem encoderWrite_spec (script : WriterScript) (sticky : Nat) (src : List Nat)
    (result : EncoderStep) :
    encoderWrite script sticky src = result ↔ EncoderTrace script 1 sticky src result := by
  constructor
  · intro equality
    rw [← equality]
    exact writeLoop_trace script src.length 1 sticky src (Nat.le_refl _)
  · intro trace
    exact writeLoop_of_trace script 1 sticky src result trace src.length (Nat.le_refl _)

structure DecoderStep where
  count : Nat
  error : Nat
  output : List Nat
  pending : List Nat
  sticky : Nat
  readSize : Nat

private def eofStatus (buffer : List Nat) : Nat :=
  if buffer.length % 2 = 0 then 1
  else
    match decode [] [buffer.getLast!] |>.status with
    | .invalid byte => 4 + byte
    | _ => 2

/-- Go 1.27.0, src/encoding/hex/hex.go:206–237. readSize is zero if no
delegated read occurs. Refill data projects the bytes returned by that read. -/
def decoderRead (pending reply dst : List Nat) (sticky replyError : Nat) : DecoderStep :=
  let refill := pending.length < 2 && sticky == 0
  let buffer := if refill then pending ++ reply else pending
  let initialError :=
    if refill then
      if replyError == 1 then eofStatus buffer else replyError
    else sticky
  let available := min dst.length (buffer.length / 2)
  let result := decode dst (buffer.take (2 * available))
  let (remaining, finalError) :=
    match result.status with
    | .invalid byte => ([], 4 + byte)
    | _ => (buffer.drop (2 * result.count), initialError)
  ⟨result.count, if remaining.length < 2 then finalError else 0,
    result.dst, remaining, finalError, if refill then 1024 - pending.length else 0⟩

theorem newEncoder_initial (identity : Nat) (heap : EncoderHeap) :
    let (slot, next) := newEncoder identity heap
    next.objects[slot]? = some ⟨identity, 0, List.replicate 1024 0⟩ ∧
      next.calls = heap.calls := by
  simp [newEncoder, -List.reduceReplicate]

/-- Every previously allocated slot and its contents survive allocation.
The only new slot is beyond all prior objects. -/
theorem newEncoder_fresh (identity : Nat) (heap : EncoderHeap) :
    let (slot, next) := newEncoder identity heap
    next.objects.length = heap.objects.length + 1 ∧
      (∀ i, i < heap.objects.length → i ≠ slot ∧ next.objects[i]? = heap.objects[i]?) := by
  simp only [newEncoder, List.length_append, List.length_singleton, true_and]
  intro i occupied
  exact ⟨Nat.ne_of_lt occupied, List.getElem?_append_left occupied⟩

theorem newDecoder_initial (identity : Nat) :
    newDecoder identity = (identity, 0, none, List.replicate 1024 0) := rfl

theorem encoderWrite_sticky (script : WriterScript) (error byte : Nat)
    (tail : List Nat) (failed : error ≠ 0) :
    encoderWrite script error (byte :: tail) = ⟨0, error, []⟩ := by
  simp [encoderWrite, writeLoop, failed]

theorem encoderWrite_partial :
    (encoderWrite ⟨1, 1, 3⟩ 0 [18, 171]).count = 1 ∧
    (encoderWrite ⟨1, 1, 3⟩ 0 [18, 171]).error = 3 ∧
    (encoderWrite ⟨1, 1, 3⟩ 0 [18, 171]).writes = [[49, 50, 97, 98]] := by decide

/-- Model a decoder allocation by the next unused token. The result also
records any delegate reads during construction. -/
def allocateDecoder (next delegate : Nat) :
    Nat × Nat × Nat × (Nat × Nat × Option (List Nat) × List Nat) :=
  (next, next + 1, 0, newDecoder delegate)

theorem allocateDecoder_spec (next delegate : Nat) :
    allocateDecoder next delegate =
      (next, next + 1, 0, (delegate, 0, none, List.replicate 1024 0)) := rfl

theorem allocateDecoder_fresh (next delegate other : Nat) :
    (allocateDecoder next delegate).1 <
      (allocateDecoder (allocateDecoder next delegate).2.1 other).1 := by
  simp [allocateDecoder]

/-- Observable state after the bounded even-length decode. A decoded
invalid byte overrides the reader error and clears buffered input. -/
private def decoderReadResult (buffer dst : List Nat) (readerError request : Nat) : DecoderStep :=
  let slots := min dst.length (buffer.length / 2)
  let decoded := decode dst (buffer.take (2 * slots))
  match decoded.status with
  | .invalid byte => ⟨decoded.count, 4 + byte, decoded.dst, [], 4 + byte, request⟩
  | _ =>
    let pending := buffer.drop (2 * decoded.count)
    ⟨decoded.count, if 2 ≤ pending.length then 0 else readerError, decoded.dst,
      pending, readerError, request⟩

private theorem decoderReadResult_eq (buffer dst : List Nat) (readerError request : Nat) :
    (let decoded := decode dst (buffer.take (2 * min dst.length (buffer.length / 2)))
     let (pending, finalError) := match decoded.status with
       | .invalid byte => ([], 4 + byte)
       | _ => (buffer.drop (2 * decoded.count), readerError)
     DecoderStep.mk decoded.count (if pending.length < 2 then finalError else 0)
       decoded.dst pending finalError request) =
      decoderReadResult buffer dst readerError request := by
  dsimp only [decoderReadResult]
  generalize decode dst (buffer.take (2 * min dst.length (buffer.length / 2))) = decoded
  cases decoded.status <;>
    by_cases leftover : 2 ≤ buffer.length - 2 * decoded.count <;>
    simp [leftover, Nat.not_lt_of_ge, Nat.lt_of_not_ge]

/-- No reads are issued when a complete pair is buffered or an error is sticky. -/
theorem decoderRead_noRefill (pending reply dst : List Nat) (sticky replyError : Nat)
    (blocked : 2 ≤ pending.length ∨ sticky ≠ 0) :
    decoderRead pending reply dst sticky replyError = decoderReadResult pending dst sticky 0 := by
  have noRefill : ¬ (pending.length < 2 ∧ sticky = 0) := by
    rcases blocked with plenty | failed <;> omega
  simpa [decoderRead, noRefill] using decoderReadResult_eq pending dst sticky 0

/-- A refill reserves space for the pending bytes, and on EOF an odd tail
is classified before the bounded even-length decode proceeds. -/
theorem decoderRead_refill (pending reply dst : List Nat) (replyError : Nat)
    (short : pending.length < 2) :
    decoderRead pending reply dst 0 replyError =
      let buffer := pending ++ reply
      let readerError :=
        if replyError = 1 ∧ buffer.length % 2 ≠ 0 then
          match (decode [] [buffer.getLast!]).status with
          | .invalid byte => 4 + byte
          | _ => 2
        else replyError
      decoderReadResult buffer dst readerError (1024 - pending.length) := by
  calc
    _ = decoderReadResult (pending ++ reply) dst
        (if replyError = 1 then eofStatus (pending ++ reply) else replyError)
        (1024 - pending.length) := by
      simpa [decoderRead, short] using decoderReadResult_eq (pending ++ reply) dst
        (if replyError = 1 then eofStatus (pending ++ reply) else replyError) (1024 - pending.length)
    _ = _ := by
      congr 1
      by_cases eof : replyError = 1
      · subst replyError
        simp only [eofStatus, true_and, ↓reduceIte]
        by_cases even : (pending ++ reply).length % 2 = 0
        · rw [ite_eq_left even, ite_eq_right (not_not_intro even)]
        · rw [ite_eq_right even, ite_eq_left even]
      · simp [eof]

theorem decoderRead_defersError :
    (decoderRead [52, 49, 52, 50] [] [125] 3 0).error = 0 ∧
    (decoderRead [52, 49, 52, 50] [] [125] 3 0).pending = [52, 50] ∧
    (decoderRead [52, 49, 52, 50] [] [125] 3 0).readSize = 0 := by decide

theorem decoderRead_oddEOF :
    (decoderRead [52] [] [125] 0 1).error = 2 ∧
    (decoderRead [33] [] [125] 0 1).error = 37 ∧
    (decoderRead [52] [49] [125] 0 1).output = [65] := by decide

end GoLean.Encoding.Hex
