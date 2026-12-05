import GoLean.Math.Rand.SourceInt63

namespace GoLean.Math.Rand

inductive ReadSource where
  | scripted (replies : List Int) (calls : Nat)
  | rng (state : SeededSource)
  | absent
  | nilRng

private def refill : ReadSource → ReadSource × Option Int
  | .scripted words calls => (.scripted words (calls + 1), words[calls]?)
  | .rng state =>
    match rngSourceInt63 (some state) with
    | none => (.rng state, none)
    | some (value, updated) => (.rng updated, some value)
  | .absent => (.absent, none)
  | .nilRng => (.nilRng, none)

structure ReadCursor where
  position : Nat
  value : Int

private def nextByte (source : ReadSource) (cursor : ReadCursor) :
    ReadSource × Option (UInt8 × ReadCursor) :=
  let (source, filled) :=
    if cursor.position = 0 then
      let (source, value) := refill source
      (source, value.map (fun v => ⟨7, v⟩))
    else (source, some cursor)
  (source, filled.map fun cur =>
    (UInt8.ofNat (cur.value % 256).toNat, ⟨cur.position - 1, cur.value / 256⟩))

private structure ReadAttempt where
  source : ReadSource
  cursor : Option ReadCursor
  output : List UInt8

private def fillBytes (source : ReadSource) (cursor : ReadCursor) : List UInt8 → ReadAttempt
  | [] => ⟨source, some cursor, []⟩
  | b :: rest =>
    match nextByte source cursor with
    | (running, none) => ⟨running, none, b :: rest⟩
    | (running, some (byte, following)) =>
      let tail := fillBytes running following rest
      {tail with output := byte :: tail.output}

structure PrivateReadResult where
  output : List UInt8
  count : Option Nat
  source : ReadSource
  position : Option Nat
  value : Option Int

/-- Go 1.27.0, src/math/rand/rand.go:282–302. None in count denotes
    a panic, while a present count denotes normal return with nil error.
    A refill updates the source immediately. The caller's position and
    value are written back only after all destination bytes are produced. -/
def privateRead (source : ReadSource) (position : Option Nat) (value : Option Int)
    (destination : List UInt8) : PrivateReadResult :=
  match position, value with
  | some pos, some val =>
    let read := fillBytes source ⟨pos, val⟩ destination
    match read.cursor with
    | none => ⟨read.output, none, read.source, position, value⟩
    | some final => ⟨read.output, some destination.length, read.source,
        some final.position, some final.value⟩
  | _, _ => ⟨destination, none, source, position, value⟩

private def emittedBytes (source : ReadSource) (cursor : ReadCursor) : Nat → ReadAttempt
  | 0 => ⟨source, some cursor, []⟩
  | length + 1 =>
    match nextByte source cursor with
    | (running, none) => ⟨running, none, []⟩
    | (running, some (byte, following)) =>
      let tail := emittedBytes running following length
      {tail with output := byte :: tail.output}

private theorem fillBytes_overlay (source : ReadSource) (cursor : ReadCursor) (dest : List UInt8) :
    fillBytes source cursor dest =
      let emitted := emittedBytes source cursor dest.length
      {emitted with output := emitted.output ++ dest.drop emitted.output.length} := by
  induction dest generalizing source cursor with
  | nil => rfl
  | cons original rest ih =>
    cases result : nextByte source cursor with
    | mk running step =>
      cases step with
      | none => simp [fillBytes, emittedBytes, result]
      | some step =>
        rcases step with ⟨byte, following⟩
        simp [fillBytes, emittedBytes, result, ih]

/-- Every produced byte replaces its corresponding destination slot.
    After a failed refill, the suffix and the caller's saved cursor
    survive, while the callback or generator effects already made remain. -/
theorem privateRead_overlay (source : ReadSource) (position : Nat) (value : Int)
    (destination : List UInt8) :
    let read := emittedBytes source ⟨position, value⟩ destination.length
    let bytes := read.output ++ destination.drop read.output.length
    privateRead source (some position) (some value) destination =
      match read.cursor with
      | none => ⟨bytes, none, read.source, some position, some value⟩
      | some updated => ⟨bytes, some destination.length, read.source,
          some updated.position, some updated.value⟩ := by
  simp only [privateRead, fillBytes_overlay]

theorem privateRead_nil (source : ReadSource) (position : Nat) (value : Int)
    (destination : List UInt8) :
    privateRead source none (some value) destination = ⟨destination, none, source, none, some value⟩ ∧
    privateRead source (some position) none destination = ⟨destination, none, source, some position, none⟩ :=
  ⟨rfl, rfl⟩

theorem privateRead_pending (source : ReadSource) (position : Nat) (value : Int) (old : UInt8)
    (pending : position ≠ 0) :
    privateRead source (some position) (some value) [old] =
      ⟨[UInt8.ofNat (value % 256).toNat], some 1, source, some (position - 1), some (value / 256)⟩ := by
  simp [privateRead, fillBytes, nextByte, pending]

theorem privateRead_scriptRefill (words : List Int) (calls : Nat) (value : Int) (old : UInt8) :
    privateRead (.scripted words calls) (some 0) (some value) [old] =
      (match words[calls]? with
       | none => ⟨[old], none, .scripted words (calls + 1), some 0, some value⟩
       | some word =>
         ⟨[UInt8.ofNat (word % 256).toNat], some 1, .scripted words (calls + 1), some 6, some (word / 256)⟩) := by
  cases h : words[calls]? <;> simp [privateRead, fillBytes, nextByte, refill, h]

theorem privateRead_rngRefill (old : SeededSource) (value : Int) (byte : UInt8) :
    privateRead (.rng old) (some 0) (some value) [byte] =
      (match rngSourceInt63 (some old) with
       | none => ⟨[byte], none, .rng old, some 0, some value⟩
       | some (word, updated) =>
         ⟨[UInt8.ofNat (word % 256).toNat], some 1, .rng updated, some 6, some (word / 256)⟩) := by
  cases h : rngSourceInt63 (some old) with
  | none => simp [privateRead, fillBytes, nextByte, refill, h]
  | some observed =>
    rcases observed with ⟨word, updated⟩
    simp [privateRead, fillBytes, nextByte, refill, h]

end GoLean.Math.Rand
