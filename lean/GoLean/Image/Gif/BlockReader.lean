namespace GoLean.Image.Gif

/-- Go 1.27.0, src/image/gif/reader.go:70–84.
The finite source either supplies bytes or reaches EOF. -/
def readFull (input : List Nat) (count : Nat) : List Nat × String × List Nat :=
  (input.take count, if input.length < count then "short" else "ok", input.drop count)

def readByte (input : List Nat) : Nat × String × List Nat :=
  match input with
  | [] => (0, "short", [])
  | b :: rest => (b, "ok", rest)

structure BlockReader where
  input : List Nat
  scratch : List Nat := List.replicate 256 0
  i : Nat := 0
  j : Nat := 0
  err : String := "ok"

/-- Go 1.27.0, src/image/gif/reader.go:130–147. -/
def blockReaderFill (state : BlockReader) : BlockReader :=
  if state.err != "ok" then state
  else
    let (size, err, input) := readByte state.input
    if err != "ok" then {state with j := 0, err, input}
    else if size == 0 then {state with j := 0, err := "EOF", input}
    else
      let (bytes, err, input) := readFull input size
      { input := input
        scratch := bytes ++ state.scratch.drop bytes.length
        i := 0
        j := if err == "ok" then size else 0
        err := err }

def blockReaderReadByte (state : BlockReader) : Nat × String × BlockReader :=
  let filled := state.i == state.j
  let next := if filled then blockReaderFill state else state
  if filled && next.err != "ok" then (0, next.err, next)
  else (next.scratch[next.i]!, "ok", {next with i := (next.i + 1) % 256})

def blockReaderRead (state : BlockReader) (count : Nat) : List Nat × String × BlockReader :=
  if count == 0 || state.err != "ok" then ([], state.err, state)
  else
    let next := if state.i == state.j then blockReaderFill state else state
    if next.err != "ok" then ([], next.err, next)
    else
      let bytes := (next.scratch.drop next.i).take (min count (next.j - next.i))
      (bytes, "ok", {next with i := next.i + bytes.length})

def blockReaderClose (state : BlockReader) : String × BlockReader :=
  let finish := fun (next : BlockReader) =>
    (if next.err == "EOF" then "ok" else if next.err != "ok" then next.err else "extra", next)
  if state.err != "ok" then finish state
  else
    let filled := state.i == state.j
    let next := if filled then blockReaderFill state else state
    if filled && (next.err != "ok" || next.j > 1) then finish next
    else finish (blockReaderFill next)

theorem readFull_zero (input : List Nat) : readFull input 0 = ([], "ok", input) := by
  simp [readFull]
theorem readByte_empty : readByte [] = (0, "short", []) := rfl
theorem blockReaderFill_sticky (state : BlockReader) (failed : state.err ≠ "ok") :
    blockReaderFill state = state := by simp [blockReaderFill, failed]
theorem blockReaderReadByte_exhausted :
    blockReaderReadByte {input := []} = (0, "short", {input := [], err := "short"}) := rfl
theorem blockReaderRead_zero (state : BlockReader) :
    blockReaderRead state 0 = ([], state.err, state) := rfl
theorem blockReaderClose_emptyTerminator :
    (blockReaderClose {input := [0]}).1 = "ok" := rfl

end GoLean.Image.Gif
