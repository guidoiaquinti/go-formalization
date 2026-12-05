namespace GoLean.Image.Gif

structure BlockWriter where
  pending : List Nat := []
  output : List Nat := []
  calls : Nat := 0
  failure : Nat := 0
  err : Bool := false

private def sink (state : BlockWriter) (bytes : List Nat) : BlockWriter :=
  if state.err then state
  else
    let calls := state.calls + 1
    if calls == state.failure then {state with calls, err := true}
    else {state with calls, output := state.output ++ bytes}

def encoderWrite (state : BlockWriter) (bytes : List Nat) : BlockWriter := sink state bytes
def encoderWriteByte (state : BlockWriter) (byte : Nat) : BlockWriter := sink state [byte]
def encoderFlush (state : BlockWriter) : BlockWriter := sink state []

/-- Go 1.27.0, src/image/gif/writer.go:65–112.
The pending list abstracts scratch-buffer contents following the count byte. -/
def blockWriterSetup (state : BlockWriter) : BlockWriter := {state with pending := []}
def blockWriterFlush (state : BlockWriter) : Bool := state.err

def blockWriterWriteByte (state : BlockWriter) (byte : Nat) : BlockWriter :=
  if state.err then state
  else
    let pending := state.pending ++ [byte]
    if pending.length < 255 then {state with pending}
    else { (encoderWrite state (255 :: pending)) with pending := [] }

def blockWriterWrite (state : BlockWriter) : List Nat → Nat × BlockWriter
  | [] => (0, state)
  | byte :: rest =>
    let next := blockWriterWriteByte state byte
    if next.err then (0, next)
    else let (count, final) := blockWriterWrite next rest; (count + 1, final)

def blockWriterClose (state : BlockWriter) : BlockWriter :=
  let written := if state.pending.isEmpty then encoderWriteByte state 0
    else encoderWrite state (state.pending.length :: state.pending ++ [0])
  encoderFlush written

theorem blockWriterSetup_empty (state : BlockWriter) : (blockWriterSetup state).pending = [] := rfl
theorem blockWriterFlush_error (state : BlockWriter) : blockWriterFlush state = state.err := rfl
theorem blockWriterWriteByte_sticky (state : BlockWriter) (byte : Nat) (failed : state.err = true) :
    blockWriterWriteByte state byte = state := by simp [blockWriterWriteByte, failed]
theorem blockWriterWrite_empty (state : BlockWriter) : blockWriterWrite state [] = (0, state) := rfl
theorem blockWriterClose_sticky (state : BlockWriter) (failed : state.err = true) :
    blockWriterClose state = state := by
  simp [blockWriterClose, encoderFlush, encoderWriteByte, encoderWrite, sink, failed]
theorem encoderWrite_sticky (state : BlockWriter) (bytes : List Nat) (failed : state.err = true) :
    encoderWrite state bytes = state := by simp [encoderWrite, sink, failed]
theorem encoderWriteByte_sticky (state : BlockWriter) (byte : Nat) (failed : state.err = true) :
    encoderWriteByte state byte = state := by simp [encoderWriteByte, sink, failed]
theorem encoderFlush_sticky (state : BlockWriter) (failed : state.err = true) :
    encoderFlush state = state := by simp [encoderFlush, sink, failed]

end GoLean.Image.Gif
