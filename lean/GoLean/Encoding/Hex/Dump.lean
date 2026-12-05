import GoLean.Encoding.Hex.Encoding

namespace GoLean.Encoding.Hex

structure DumpState where
  total : Nat
  used : Nat
  right : List Nat
  closed : Bool
  deriving DecidableEq

structure DumpResult where
  state : DumpState
  count : Nat
  error : Nat
  calls : List (List Nat)
  deriving DecidableEq

structure DumperInit where
  identity : Nat
  writer : Nat
  state : DumpState
  rightScratch : List Nat
  byteScratch : List Nat
  writerCalls : List (List Nat)
  deriving DecidableEq

/-- Go 1.27.0, src/encoding/hex/hex.go:242–255.
The next identity token represents a fresh allocation without exposing addresses. -/
def dumper (writer nextIdentity : Nat) : DumperInit × Nat :=
  (⟨nextIdentity, writer, ⟨0, 0, [], false⟩, List.replicate 18 0,
    List.replicate 14 0, []⟩, nextIdentity + 1)

private def printable (byte : Nat) : Nat :=
  if 32 ≤ byte && byte ≤ 126 then byte else 46

private def offset (word : Nat) : List Nat :=
  encodeToString [word / 16777216 % 256, word / 65536 % 256,
    word / 256 % 256, word % 256] ++ [32, 32]

private def separator (used : Nat) : List Nat :=
  if used == 7 then [32, 32]
  else if used == 15 then [32, 32, 124]
  else [32]

/-- Writer count is ignored. Error token one denotes the scripted delegate
error, and token two denotes the dumper's own closed error. -/
private def emit (failAt : Nat) (bytes : List Nat) (result : DumpResult) : DumpResult :=
  let calls := result.calls ++ [bytes]
  { result with calls, error := if calls.length == failAt then 1 else 0 }

private def pushByte (failAt byte : Nat) (result : DumpResult) : DumpResult :=
  if result.error != 0 then result
  else
    let state := result.state
    let result := if state.used == 0 then emit failAt (offset state.total) result else result
    if result.error != 0 then result
    else
      let result := emit failAt (encodeToString [byte] ++ separator state.used) result
      if result.error != 0 then result
      else
        let state : DumpState := ⟨state.total + 1, state.used + 1, state.right ++ [printable byte], state.closed⟩
        let result := { result with state, count := result.count + 1 }
        if state.used != 16 then result
        else
          let result := emit failAt (state.right ++ [124, 10]) result
          if result.error != 0 then result
          else { result with state := { state with used := 0, right := [] } }

/-- Go 1.27.0, src/encoding/hex/hex.go:262–318. Includes the state reached
when a writer error interrupts an offset, digit or right-column call.
A retry of Write with used = 16 after a failed right-column write is outside the domain. -/
def dumperWrite (state : DumpState) (data : List Nat) (failAt : Nat) : DumpResult :=
  if state.closed then ⟨state, 0, 2, []⟩
  else data.foldl (fun result byte => pushByte failAt byte result) ⟨state, 0, 0, []⟩

private def pad (failAt : Nat) (result : DumpResult) : DumpResult :=
  if result.error != 0 then result
  else
    let next := emit failAt ([32, 32] ++ separator result.state.used) result
    if next.error != 0 then next
    else { next with state := { result.state with used := result.state.used + 1 } }

/-- Go 1.27.0, src/encoding/hex/hex.go:321–351. Closing marks the state
before padding or calling the writer, including when a writer call fails. -/
def dumperClose (state : DumpState) (failAt : Nat) : DumpResult :=
  if state.closed then ⟨state, 0, 0, []⟩
  else
    let start : DumpResult := ⟨{ state with closed := true }, 0, 0, []⟩
    if state.used == 0 then start
    else
      let result := (List.replicate (16 - state.used) ()).foldl (fun r _ => pad failAt r) start
      if result.error != 0 then result
      else emit failAt (state.right ++ [124, 10]) result

/-- Go 1.27.0, src/encoding/hex/hex.go:146–160. The builder consumes the
complete output of one successful Write and one successful Close. -/
def dump (data : List Nat) : List Nat :=
  if data.isEmpty then []
  else
    let written := dumperWrite (dumper 0 0).1.state data 0
    (written.calls ++ (dumperClose written.state 0).calls).flatten

theorem dumper_initial (writer nextIdentity : Nat) :
    dumper writer nextIdentity =
      (⟨nextIdentity, writer, ⟨0, 0, [], false⟩, List.replicate 18 0,
        List.replicate 14 0, []⟩, nextIdentity + 1) := rfl

theorem dumper_fresh (writer nextIdentity : Nat) :
    (dumper writer nextIdentity).1.identity ≠
      (dumper writer (dumper writer nextIdentity).2).1.identity := by
  simp [dumper]

theorem dumperWrite_closed (state : DumpState) (data : List Nat) (failAt : Nat)
    (closed : state.closed = true) :
    dumperWrite state data failAt = ⟨state, 0, 2, []⟩ := by
  simp [dumperWrite, closed]

/-- A call checkpoint stores the bytes attempted and the state to commit
if the delegate accepts them. -/
private structure WriteCheckpoint where
  bytes : List Nat
  state : DumpState
  count : Nat

private def writeCommitted (state : DumpState) (byte : Nat) : DumpState :=
  ⟨state.total + 1, state.used + 1, state.right ++ [printable byte], state.closed⟩

private def writeNext (state : DumpState) (byte : Nat) : DumpState :=
  let written := writeCommitted state byte
  if written.used = 16 then {written with used := 0, right := []} else written

private def byteCheckpoints (state : DumpState) (count byte : Nat) : List WriteCheckpoint :=
  let written := writeCommitted state byte
  let header := if state.used = 0 then [⟨offset state.total, state, count⟩] else []
  let field := ⟨encodeToString [byte] ++ separator state.used, written, count + 1⟩
  let tail := if written.used = 16 then
    [⟨written.right ++ [124, 10], writeNext state byte, count + 1⟩] else []
  header ++ [field] ++ tail

/-- Plan all events assuming successful callbacks, then replay only through
the first failure. The failed event is attempted without committing its
checkpoint. -/
private def writeCheckpoints (state : DumpState) (count : Nat) :
    List Nat → List WriteCheckpoint
  | [] => []
  | byte :: rest =>
    byteCheckpoints state count byte ++ writeCheckpoints (writeNext state byte) (count + 1) rest

private def replayCheckpoint (failAt : Nat) (result : DumpResult)
    (checkpoint : WriteCheckpoint) : DumpResult :=
  if result.error ≠ 0 then result
  else
    let calls := result.calls ++ [checkpoint.bytes]
    if calls.length = failAt then {result with calls, error := 1}
    else ⟨checkpoint.state, checkpoint.count, 0, calls⟩

private theorem pushByte_failed (failAt : Nat) (data : List Nat) (result : DumpResult)
    (failed : result.error ≠ 0) :
    data.foldl (fun r b => pushByte failAt b r) result = result := by
  induction data with
  | nil => rfl
  | cons byte rest ih =>
    rw [List.foldl_cons]
    have stop : pushByte failAt byte result = result := by simp [pushByte, failed]
    rw [stop, ih]

private theorem replayCheckpoint_failed (failAt : Nat) (events : List WriteCheckpoint)
    (result : DumpResult) (failed : result.error ≠ 0) :
    events.foldl (replayCheckpoint failAt) result = result := by
  induction events with
  | nil => rfl
  | cons event rest ih =>
    rw [List.foldl_cons]
    have stop : replayCheckpoint failAt result event = result := by
      simp [replayCheckpoint, failed]
    rw [stop, ih]

private theorem pushByte_checkpoints (failAt byte : Nat) (result : DumpResult) :
    pushByte failAt byte result =
      (byteCheckpoints result.state result.count byte).foldl (replayCheckpoint failAt) result := by
  by_cases live : result.error = 0
  · by_cases header : result.state.used = 0 <;>
      by_cases boundary : result.state.used + 1 = 16 <;>
      simp only [pushByte, byteCheckpoints, writeCommitted, writeNext, live, header, boundary,
        ne_eq, not_true_eq_false, beq_iff_eq, ↓reduceIte,
        List.nil_append, List.cons_append, List.foldl_cons, List.foldl_nil, replayCheckpoint,
        emit, List.length_append, List.length_cons, List.length_nil] <;>
      split <;> simp_all <;>
      try (split <;> simp_all) <;>
      try (split <;> simp_all)
  · rw [replayCheckpoint_failed _ _ _ live]
    simp [pushByte, live]

private theorem pushByte_committed (failAt byte : Nat) (result : DumpResult)
    (success : (pushByte failAt byte result).error = 0) :
    (pushByte failAt byte result).state = writeNext result.state byte ∧
      (pushByte failAt byte result).count = result.count + 1 := by
  by_cases live : result.error = 0
  · rw [pushByte_checkpoints] at success ⊢
    by_cases header : result.state.used = 0 <;>
      by_cases boundary : result.state.used + 1 = 16 <;>
      simp only [byteCheckpoints, writeCommitted, writeNext, live, header, boundary,
        ne_eq, not_true_eq_false, not_false_eq_true, ↓reduceIte, List.nil_append,
        List.cons_append, List.foldl_cons, List.foldl_nil, replayCheckpoint,
        List.length_append, List.length_cons, List.length_nil] at * <;>
      split at success <;> simp_all <;>
      try (split at success <;> simp_all) <;>
      try (split at success <;> simp_all)
  · simp [pushByte, live] at success

private theorem write_replay (failAt : Nat) (data : List Nat) (start : DumpResult) :
    data.foldl (fun result byte => pushByte failAt byte result) start =
      (writeCheckpoints start.state start.count data).foldl (replayCheckpoint failAt) start := by
  induction data generalizing start with
  | nil => rfl
  | cons byte rest ih =>
    rw [List.foldl_cons, writeCheckpoints, List.foldl_append, ← pushByte_checkpoints]
    by_cases failed : (pushByte failAt byte start).error ≠ 0
    · rw [pushByte_failed _ _ _ failed, replayCheckpoint_failed _ _ _ failed]
    · have success := pushByte_committed failAt byte start (by omega)
      rw [ih, success.1, success.2]

theorem dumperWrite_spec (state : DumpState) (data : List Nat) (failAt : Nat) :
    dumperWrite state data failAt =
      if state.closed then ⟨state, 0, 2, []⟩
      else (writeCheckpoints state 0 data).foldl (replayCheckpoint failAt) ⟨state, 0, 0, []⟩ := by
  simp [dumperWrite, write_replay]

theorem dumperWrite_rightColumnFailure :
    dumperWrite ⟨15, 15, List.replicate 15 88, false⟩ [65] 2 =
      ⟨⟨16, 16, List.replicate 15 88 ++ [65], false⟩, 1, 1,
        [[52, 49, 32, 32, 124], List.replicate 15 88 ++ [65, 124, 10]]⟩ := by decide

theorem dumperClose_closed (state : DumpState) (failAt : Nat)
    (closed : state.closed = true) :
    dumperClose state failAt = ⟨state, 0, 0, []⟩ := by
  simp [dumperClose, closed]

/-- The padding phase attempts one field per remaining column and only
advances the cursor for accepted writes. Rejection ends the phase. -/
private def closePadding (failAt : Nat) : Nat → DumpResult → DumpResult
  | 0, current => current
  | n + 1, current =>
    if current.error ≠ 0 then current
    else
      let trace := current.calls ++ [[32, 32] ++ separator current.state.used]
      if current.calls.length + 1 = failAt then {current with calls := trace, error := 1}
      else closePadding failAt n
        {current with calls := trace, state := {current.state with used := current.state.used + 1}}

private theorem pad_failed (failAt n : Nat) (current : DumpResult) (failed : current.error ≠ 0) :
    (List.replicate n ()).foldl (fun r _ => pad failAt r) current = current := by
  induction n with
  | zero => rfl
  | succ n ih =>
    rw [List.replicate_succ, List.foldl_cons]
    have same : pad failAt current = current := by simp [pad, failed]
    rw [same]
    exact ih

private theorem pad_spec (failAt n : Nat) (current : DumpResult) :
    (List.replicate n ()).foldl (fun r _ => pad failAt r) current =
      closePadding failAt n current := by
  induction n generalizing current with
  | zero => rfl
  | succ n ih =>
    by_cases ready : current.error = 0
    · by_cases failed : current.calls.length + 1 = failAt
      · let next := {current with
          calls := current.calls ++ [[32, 32] ++ separator current.state.used], error := 1}
        have step : pad failAt current = next := by simp [next, pad, emit, ready, failed]
        rw [List.replicate_succ, List.foldl_cons, step, pad_failed failAt n next (by simp [next])]
        simp [closePadding, ready, failed, next]
      · let next := {current with
          calls := current.calls ++ [[32, 32] ++ separator current.state.used]
          state := {current.state with used := current.state.used + 1}}
        have step : pad failAt current = next := by simp [next, pad, emit, ready, failed]
        rw [List.replicate_succ, List.foldl_cons, step, ih]
        simp [closePadding, ready, failed, next]
    · simp [closePadding, ready, pad_failed]

/-- Every close is determined by the initial closed flag, the padding
phase, and the final right column when all padding writes succeeded. -/
theorem dumperClose_spec (state : DumpState) (failAt : Nat) :
    dumperClose state failAt =
      if state.closed then ⟨state, 0, 0, []⟩
      else
        let start : DumpResult := ⟨{state with closed := true}, 0, 0, []⟩
        if state.used = 0 then start
        else
          let padded := closePadding failAt (16 - state.used) start
          if padded.error ≠ 0 then padded
          else
            {padded with
              calls := padded.calls ++ [state.right ++ [124, 10]]
              error := if padded.calls.length + 1 = failAt then 1 else 0} := by
  simp [dumperClose, pad_spec, emit]

theorem dumperClose_firstPadFailure :
    dumperClose ⟨7, 7, List.replicate 7 88, false⟩ 1 =
      ⟨⟨7, 7, List.replicate 7 88, true⟩, 0, 1, [[32, 32, 32, 32]]⟩ := by decide

theorem dump_empty : dump [] = [] := rfl

theorem dump_singleA :
    dump [65] = ("00000000  41                                                |A|\n".toList.map Char.toNat) := by decide

private def layoutGap (column : Nat) : List Nat :=
  List.replicate (if column = 7 ∨ column = 15 then 2 else 1) 32 ++
    (if column = 15 then [124] else [])

private theorem separator_layout (column : Nat) : separator column = layoutGap column := by
  by_cases middle : column = 7 <;> by_cases endLine : column = 15 <;>
    simp_all [separator, layoutGap]

private def layoutOffset (total : Nat) : List Nat :=
  encodeToString (([3, 2, 1, 0] : List Nat).map (fun i => total / 256^i % 256)) ++ [32, 32]

private theorem offset_layout (total : Nat) : offset total = layoutOffset total := by
  simp [offset, layoutOffset]

private def layoutASCII (byte : Nat) : Nat :=
  if byte < 32 ∨ 126 < byte then 46 else byte

private theorem printable_layout (byte : Nat) : printable byte = layoutASCII byte := by
  by_cases low : byte < 32
  · have below : ¬ 32 ≤ byte := by omega
    simp [printable, layoutASCII, low, below]
  · have lower : 32 ≤ byte := by omega
    by_cases high : byte ≤ 126
    · have bounded : ¬ 126 < byte := by omega
      simp [printable, layoutASCII, lower, high, low, bounded]
    · have above : 126 < byte := by omega
      simp [printable, layoutASCII, above, high]

/-- The padding fields in a row are determined by their columns. -/
private def paddingFields (column : Nat) : Nat → List (List Nat)
  | 0 => []
  | n + 1 => ([32, 32] ++ layoutGap column) :: paddingFields (column + 1) n

private theorem closePadding_success (n : Nat) (r : DumpResult) (ready : r.error = 0) :
    (closePadding 0 n r).calls = r.calls ++ paddingFields r.state.used n ∧
    (closePadding 0 n r).error = 0 := by
  induction n generalizing r with
  | zero => simp [closePadding, paddingFields, ready]
  | succ n ih =>
    have step := ih {r with
      calls := r.calls ++ [[32, 32] ++ separator r.state.used]
      state := {r.state with used := r.state.used + 1}} ready
    simp only [closePadding, ready, ne_eq, not_true_eq_false, ↓reduceIte, Nat.add_one_ne_zero]
    rw [ready] at step
    refine ⟨step.1.trans ?_, step.2⟩
    simp [paddingFields, separator_layout, List.append_assoc]

/-- Format the unfinished row from its column and the already accumulated
ASCII bytes. Column zero has no unfinished row. -/
private def endRow (column : Nat) (right : List Nat) : List Nat :=
  if column = 0 then []
  else (paddingFields column (16 - column)).flatten ++ right ++ [124, 10]

private theorem close_layout (state : DumpState) (openState : state.closed = false) :
    (dumperClose state 0).calls.flatten = endRow state.used state.right := by
  by_cases empty : state.used = 0
  · simp [dumperClose_spec, openState, empty, endRow]
  · have pad := closePadding_success (16 - state.used)
      ⟨{state with closed := true}, 0, 0, []⟩ rfl
    simp [dumperClose_spec, openState, empty, endRow, pad.1, pad.2, List.append_assoc]

/-- Column-based layout. An offset begins each row; a hexadecimal field
adds its printable byte to the right column; field sixteen ends the row.
The last, possibly partial row is padded by its remaining fields. -/
private def renderLayout (total column : Nat) (right : List Nat) : List Nat → List Nat
  | [] => endRow column right
  | byte :: more =>
    let begin := if column = 0 then layoutOffset total else []
    let field := encodeToString [byte] ++ layoutGap column
    let ascii := right ++ [layoutASCII byte]
    if column = 15 then
      begin ++ field ++ ascii ++ [124, 10] ++ renderLayout (total + 1) 0 [] more
    else begin ++ field ++ renderLayout (total + 1) (column + 1) ascii more

private theorem push_layout (byte : Nat) (start : DumpResult) (ready : start.error = 0) :
    let s := start.state
    let next := pushByte 0 byte start
    let begin := if s.used = 0 then [offset s.total] else []
    let field := encodeToString [byte] ++ separator s.used
    let ascii := s.right ++ [printable byte]
    next =
      if s.used = 15 then
        ⟨⟨s.total + 1, 0, [], s.closed⟩, start.count + 1, 0,
          start.calls ++ begin ++ [field, ascii ++ [124, 10]]⟩
      else
        ⟨⟨s.total + 1, s.used + 1, ascii, s.closed⟩, start.count + 1, 0,
          start.calls ++ begin ++ [field]⟩ := by
  by_cases begin : start.state.used = 0 <;> by_cases endLine : start.state.used = 15 <;>
    simp_all [pushByte, emit, List.append_assoc]

private theorem write_layout (data : List Nat) (start : DumpResult)
    (ready : start.error = 0) (openState : start.state.closed = false) :
    let written := data.foldl (fun r b => pushByte 0 b r) start
    (written.calls ++ (dumperClose written.state 0).calls).flatten =
      start.calls.flatten ++
        renderLayout start.state.total start.state.used start.state.right data := by
  induction data generalizing start with
  | nil => simp [renderLayout, close_layout start.state openState]
  | cons byte more ih =>
    rw [List.foldl_cons]
    have readyNext : (pushByte 0 byte start).error = 0 := by
      rw [push_layout byte start ready]
      split <;> rfl
    have openNext : (pushByte 0 byte start).state.closed = false := by
      rw [push_layout byte start ready]
      split <;> exact openState
    dsimp only
    rw [ih _ readyNext openNext, push_layout byte start ready]
    dsimp only [renderLayout]
    split <;> rename_i line
    all_goals
      by_cases begin : start.state.used = 0 <;>
        simp [begin, offset_layout, separator_layout, printable_layout, List.append_assoc]

theorem dump_layout (data : List Nat) :
    dump data = renderLayout 0 0 [] data := by
  cases data with
  | nil => rfl
  | cons byte more =>
    simpa [dump, dumper, dumperWrite] using
      write_layout (byte :: more) ⟨⟨0, 0, [], false⟩, 0, 0, []⟩ rfl rfl

end GoLean.Encoding.Hex
