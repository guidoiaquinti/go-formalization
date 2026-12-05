namespace GoLean.Math.Rand

structure ReadState where
  value : Nat
  remaining : Nat
  calls : Nat
  deriving DecidableEq

private def readByte (source : Nat → Nat) (state : ReadState) : Nat × ReadState :=
  let filled :=
    if state.remaining = 0 then ⟨source state.calls, 7, state.calls + 1⟩
    else state
  (filled.value % 256, ⟨filled.value / 256, filled.remaining - 1, filled.calls⟩)

/-- Go 1.27.0, src/math/rand/rand.go:272–301. The source supplies a
nonnegative word for each Int63 call. Each completed read returns its
requested length and nil error, represented here by the output and state. -/
def randRead (source : Nat → Nat) (state : ReadState) : Nat → List Nat × ReadState
  | 0 => ([], state)
  | n + 1 =>
    let (byte, next) := readByte source state
    let (tail, final) := randRead source next n
    (byte :: tail, final)

theorem randRead_length (source : Nat → Nat) (state : ReadState) (n : Nat) :
    (randRead source state n).1.length = n := by
  induction n generalizing state with
  | zero => rfl
  | succ n ih => simp [randRead, ih]

theorem randRead_empty (source : Nat → Nat) (state : ReadState) :
    randRead source state 0 = ([], state) := rfl

theorem randRead_pendingByte (source : Nat → Nat) (state : ReadState)
    (pending : state.remaining ≠ 0) :
    randRead source state 1 =
      ([state.value % 256], ⟨state.value / 256, state.remaining - 1, state.calls⟩) := by
  simp [randRead, readByte, pending]

theorem randRead_refillByte (source : Nat → Nat) (value calls : Nat) :
    randRead source ⟨value, 0, calls⟩ 1 =
      ([source calls % 256], ⟨source calls / 256, 6, calls + 1⟩) := rfl

theorem randRead_split (source : Nat → Nat) (state : ReadState) (first second : Nat) :
    randRead source state (first + second) =
      let a := randRead source state first
      let b := randRead source a.2 second
      (a.1 ++ b.1, b.2) := by
  induction first generalizing state with
  | zero => simp [randRead]
  | succ n ih => simp [show n + 1 + second = n + second + 1 by omega, randRead, ih]

theorem randRead_word (source : Nat → Nat) (value calls : Nat) :
    randRead source ⟨value, 0, calls⟩ 7 =
      let word := source calls
      ([(word / 256^0) % 256, (word / 256^1) % 256, (word / 256^2) % 256,
        (word / 256^3) % 256, (word / 256^4) % 256, (word / 256^5) % 256,
        (word / 256^6) % 256], ⟨word / 256^7, 0, calls + 1⟩) := by
  simp [randRead, readByte, Nat.div_div_eq_div_mul]

end GoLean.Math.Rand
