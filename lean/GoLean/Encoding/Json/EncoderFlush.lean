import GoLean.Encoding.Json.EncoderFlushPolicy

namespace GoLean.Encoding.Json

inductive FlushWriter where
  | absent
  | buffer
  | ordinary (respond : List Nat → Nat × Bool)

structure FlushResult where
  offset : Nat
  pending : List Nat
  sent : List Nat
  failed : Bool
  grew : Bool

-- The capacity is measured after optionally appending the newline.
-- grew records the private encoder buffer growth decision.
-- https://github.com/golang/go/blob/go1.27.0/src/encoding/json/jsontext/encode.go#L157-L225
def encoderFlush (writer : FlushWriter) (last : BitVec 64) (depth offset capacity : Nat)
    (omitNewline : Bool) (pending : List Nat) : FlushResult :=
  let unchanged : FlushResult := ⟨offset, pending, [], false, false⟩
  if encoderAvoidFlush last pending then unchanged
  else
    let body := if depth == 1 && !omitNewline then pending ++ [10] else pending
    match writer with
    | .absent => unchanged
    | .buffer => ⟨offset + body.length, [], body, false, false⟩
    | .ordinary respond =>
      let (n, failed) := respond body
      let offset := offset + n
      if failed then ⟨offset, body.drop n, body.take n, true, false⟩
      else
        let grew := decide (capacity ≤ 2048 ∧ capacity < offset / 2)
        ⟨offset, [], body.take n, false, grew⟩

theorem encoderFlush_suppressed (writer : FlushWriter) (last : BitVec 64)
    (depth offset capacity : Nat) (omitNL : Bool) (pending : List Nat)
    (h : encoderAvoidFlush last pending = true) :
    encoderFlush writer last depth offset capacity omitNL pending =
      ⟨offset, pending, [], false, false⟩ := by
  simp [encoderFlush, h]

theorem encoderFlush_writeError (last : BitVec 64) (depth offset capacity n : Nat)
    (pending : List Nat) (h : encoderAvoidFlush last pending = false) :
    encoderFlush (.ordinary (fun _ => (n, true))) last depth offset capacity true pending =
      ⟨offset + n, pending.drop n, pending.take n, true, false⟩ := by
  simp [encoderFlush, h]

end GoLean.Encoding.Json
