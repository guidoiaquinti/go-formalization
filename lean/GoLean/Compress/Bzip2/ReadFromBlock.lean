namespace GoLean.Compress.Bzip2

structure RLEState where
  position : Nat
  used : Nat := 0
  lastByte : Int := -1
  byteRepeats : Nat := 0
  repeats : Nat := 0

private def pump (table : Array Nat) (capacity : Nat) (state : RLEState)
    (fuel : Nat) : List Nat × RLEState :=
  match fuel with
  | 0 => ([], state)
  | fuel + 1 =>
    if capacity == 0 then ([], state)
    else if state.repeats > 0 then
      let remaining := state.repeats - 1
      let next := { state with
        repeats := remaining
        lastByte := if remaining == 0 then -1 else state.lastByte }
      let (bytes, final) := pump table (capacity - 1) next fuel
      (state.lastByte.toNat :: bytes, final)
    else if state.used < table.size then
      let word := table[state.position]!
      let byte := word &&& 255
      let next := {state with position := word >>> 8, used := state.used + 1}
      if state.byteRepeats == 3 then
        pump table capacity {next with repeats := byte, byteRepeats := 0} fuel
      else
        let history := if state.lastByte == Int.ofNat byte then state.byteRepeats + 1 else 0
        let next := {next with lastByte := Int.ofNat byte, byteRepeats := history}
        let (bytes, final) := pump table (capacity - 1) next fuel
        (byte :: bytes, final)
    else ([], state)

/-- Go 1.27.0, src/compress/bzip2/bzip2.go:110–160.
The table contains valid packed links. Each loop consumes an input entry
or an output slot, so the sum of those two bounds supplies recursion fuel. -/
def readFromBlock (table : Array Nat) (capacity : Nat) (state : RLEState) :
    List Nat × RLEState :=
  pump table capacity state (capacity + (table.size - state.used))

theorem readFromBlock_emptyBuffer (table : Array Nat) (state : RLEState) :
    readFromBlock table 0 state = ([], state) := by
  unfold readFromBlock
  cases table.size - state.used <;> simp [pump]

end GoLean.Compress.Bzip2
