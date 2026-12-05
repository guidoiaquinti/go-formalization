import GoLean.Encoding.Binary.PublicBuffer

namespace GoLean.Encoding.Binary

structure StreamReadResult where
  status : String
  state : List Nat
  requests : List Nat

private def encodedWidth (kind : FastKind) (form : FastForm) (words : List Nat) : Nat :=
  if form = .slice then words.length * fastWidth kind else fastWidth kind

private def readFully (chunk : Nat) (terminal : String) :
    Nat → Nat → Nat → List Nat × String
  | 0, _, _ => ([], "other")
  | fuel + 1, needed, available =>
    if needed = 0 then ([], "ok")
    else
      let used := min (min needed chunk) available
      if used = needed then ([needed], "ok")
      else if used = available then ([needed], terminal)
      else
        let (rest, result) := readFully chunk terminal fuel (needed - used) (available - used)
        (needed :: rest, result)

def binaryRead (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (source : List (BitVec 8)) (chunk : Nat) (terminal : String) :
    StreamReadResult :=
  if form = .unsupported ∨ (namedByte ∧ form = .scalar) then ⟨"type", words, []⟩
  else
    let n := encodedWidth kind form words
    let (requests, err) := readFully (max 1 chunk) terminal (n + 1) n source.length
    if err != "ok" then
      ⟨if err == "eof" && source.length != 0 then "unexpected" else err, words, requests⟩
    else
      let decoded := binaryDecode big namedByte kind form (source.take n) words
      ⟨decoded.status, decoded.state, requests⟩

structure StreamWriteResult where
  status : String
  output : List (BitVec 8)
  calls : Nat
  aliases : Bool

def binaryWrite (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (response : String) : StreamWriteResult :=
  if form = .unsupported then ⟨"type", [], 0, false⟩
  else
    let n := encodedWidth kind form words
    let encoded := binaryEncode big kind form words (List.replicate n 0)
    ⟨response, encoded.state, 1, !namedByte && kind == .uint8 && form == .slice && n != 0⟩

theorem binaryRead_bad_form (big namedByte : Bool) (kind : FastKind) (words : List Nat)
    (source : List (BitVec 8)) (chunk : Nat) (terminal : String) :
    (binaryRead big namedByte kind .unsupported words source chunk terminal).requests = [] := by
  simp [binaryRead]

theorem binaryWrite_bad_form (big namedByte : Bool) (kind : FastKind) (words : List Nat)
    (response : String) :
    (binaryWrite big namedByte kind .unsupported words response).calls = 0 :=
  rfl


/-- Requests are made for the full remaining size. A callback finishes the
schedule when it can fill that request or when the available source ends. -/
private def readSchedule (chunk : Nat) (terminal : String) :
    Nat → Nat → Nat → List Nat × String
  | 0, _, _ => ([], "other")
  | fuel + 1, needed, available =>
    if needed = 0 then ([], "ok")
    else if needed ≤ chunk ∧ needed ≤ available then ([needed], "ok")
    else if available ≤ chunk ∧ available < needed then ([needed], terminal)
    else
      let tail := readSchedule chunk terminal fuel (needed - chunk) (available - chunk)
      (needed :: tail.1, tail.2)

private theorem readFully_schedule (chunk fuel needed available : Nat) (terminal : String) :
    readFully chunk terminal fuel needed available =
      readSchedule chunk terminal fuel needed available := by
  induction fuel generalizing needed available with
  | zero => rfl
  | succ fuel ih =>
    by_cases empty : needed = 0
    · simp [readFully, readSchedule, empty]
    · by_cases filled : needed ≤ chunk ∧ needed ≤ available
      · rw [readFully, readSchedule, ite_eq_right empty, ite_eq_right empty, ite_eq_left filled,
          Nat.min_eq_left filled.1, Nat.min_eq_left filled.2, ite_eq_left rfl]
      · by_cases ends : available ≤ chunk ∧ available < needed
        · have ends' : available ≤ min needed chunk :=
            Nat.le_min.mpr ⟨Nat.le_of_lt ends.2, ends.1⟩
          simp [readFully, readSchedule, empty, filled, ends, Nat.min_eq_right ends',
            Nat.ne_of_lt ends.2]
        · have progresses : chunk < needed ∧ chunk < available := by omega
          simp [readFully, readSchedule, empty, filled, ends,
            Nat.min_eq_right (Nat.le_of_lt progresses.1),
            Nat.min_eq_left (Nat.le_of_lt progresses.2), Nat.ne_of_lt progresses.1,
            Nat.ne_of_lt progresses.2, ih]

theorem binaryRead_layout (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (source : List (BitVec 8)) (chunk : Nat) (terminal : String) :
    binaryRead big namedByte kind form words source chunk terminal =
      if form = .unsupported ∨ (namedByte = true ∧ form = .scalar) then
        ⟨"type", words, []⟩
      else
        let needed := if form = .slice then words.length * fastWidth kind else fastWidth kind
        let (requests, status) := readSchedule (max 1 chunk) terminal
          (needed + 1) needed source.length
        if status = "ok" then
          let decoded := binaryDecode big namedByte kind form (source.take needed) words
          ⟨decoded.status, decoded.state, requests⟩
        else
          ⟨if status = "eof" ∧ source ≠ [] then "unexpected" else status, words, requests⟩ := by
  simp only [binaryRead, encodedWidth, readFully_schedule]
  split <;> try rfl
  cases readSchedule (max 1 chunk) terminal
    ((if form = .slice then words.length * fastWidth kind else fastWidth kind) + 1)
    (if form = .slice then words.length * fastWidth kind else fastWidth kind) source.length with
  | mk requests status =>
    by_cases ok : status = "ok" <;> simp [ok]

theorem binaryWrite_layout (big namedByte : Bool) (kind : FastKind) (form : FastForm)
    (words : List Nat) (response : String) :
    binaryWrite big namedByte kind form words response =
      if form = .unsupported then ⟨"type", [], 0, false⟩
      else
        let needed := if form = .slice then words.length * fastWidth kind else fastWidth kind
        let cells := List.replicate needed (0 : BitVec 8)
        ⟨response, (encodeFast big kind form words cells).2, 1,
          decide (namedByte = false ∧ kind = .uint8 ∧ form = .slice ∧ needed ≠ 0)⟩ := by
  cases kind <;> cases form <;> cases namedByte <;>
    simp [binaryWrite, binaryEncode_spec, encodedWidth, bufferWidth, intDataSize, encodeFast, fastWidth, Nat.mul_comm]
  cases words <;> rfl

end GoLean.Encoding.Binary
