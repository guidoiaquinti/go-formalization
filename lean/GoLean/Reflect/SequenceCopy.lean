namespace GoLean.Reflect.SequenceCopy

structure Fixture where
  data : List Nat
  start : Nat
  length : Nat
  capacity : Nat
  source : Nat
  amount : Nat
  mode : Nat

structure Result where
  error : Nat
  backing : List Nat
  output : List Nat := []
  shared : Bool := false
  copied : Nat := 0

private def window (data : List Nat) (start length : Nat) : List Nat :=
  (data.drop start).take length

private def write (data : List Nat) (start : Nat) : List Nat → List Nat
  | [] => data
  | value :: rest => write (data.set start value) (start+1) rest

private def appendValues (f : Fixture) (shared : Bool) (start : Nat) :
    Nat → Nat → List Nat → Result
  | fuel+1, index, state =>
    if f.mode = 2 && index = f.amount/2 then
      ⟨2, if shared then state else f.data, [], false, 0⟩
    else
      let value := (if shared then state else f.data)[f.source+index]!
      appendValues f shared start fuel (index+1) (state.set (start+f.length+index) value)
  | 0, _, state =>
    ⟨0, if shared then state else f.data, window state start (f.length+f.amount), shared, 0⟩

/-- Go 1.27.0 src/reflect/value.go:2803–2811. Append sequentially, reading
live backing elements when the source Values and destination alias. -/
def append (f : Fixture) : Result :=
  if f.mode = 1 then ⟨1, f.data, [], false, 0⟩ else
    let shared := f.length+f.amount ≤ f.capacity
    let (start, state) := if shared then (f.start, f.data)
      else (0, window f.data f.start f.length ++ List.replicate f.amount 0)
    appendValues f shared start f.amount 0 state

/-- Go 1.27.0 src/reflect/value.go:2815–2824. Validate before copying
the source slice, with snapshot semantics on overlap. -/
def appendSlice (f : Fixture) : Result :=
  if f.mode = 1 || f.mode = 3 then ⟨1, f.data, [], false, 0⟩
  else if f.mode = 2 then ⟨3, f.data, [], false, 0⟩
  else
    let values := window f.data f.source f.amount
    let shared := f.length+f.amount ≤ f.capacity
    let backing := if shared then write f.data (f.start+f.length) values else f.data
    ⟨0, backing, window f.data f.start f.length ++ values, shared, 0⟩

/-- Go 1.27.0 src/reflect/value.go:2834–2882. Validate operand shapes
and copy the overlapping prefix using the original source bytes. -/
def copy (f : Fixture) : Result :=
  if f.mode = 1 || f.mode = 3 then ⟨4, f.data, [], false, 0⟩
  else if f.mode = 2 then ⟨5, f.data, [], false, 0⟩
  else
    let count := min f.length f.amount
    let values := window f.data f.source count
    ⟨0, write f.data f.start values, [], false, count⟩

theorem append_wrongKind (f : Fixture) (h : f.mode = 1) : (append f).backing = f.data := by
  simp [append, h]

theorem appendSlice_wrongType (f : Fixture) (h : f.mode = 2) :
    (appendSlice f).backing = f.data := by simp [appendSlice, h]

theorem copy_wrongType (f : Fixture) (h : f.mode = 2) : (copy f).backing = f.data := by
  simp [copy, h]

end GoLean.Reflect.SequenceCopy
