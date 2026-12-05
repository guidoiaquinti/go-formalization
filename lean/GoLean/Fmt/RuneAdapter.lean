import GoLean.Unicode.Utf8.FullRune
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Fmt

structure RuneAdapter where
  input : List Nat
  pending : List Nat := []
  peek : Int := -1
  terminalError : Nat := 1

/-- Go 1.27.0 fmt/scan.go:314–328. The error tag is zero for a byte,
one for EOF, and two for another reader error. -/
def adapterReadByte (state : RuneAdapter) : Nat × Nat × RuneAdapter :=
  match state.pending, state.input with
  | b :: rest, _ => (b, 0, { state with pending := rest })
  | [], b :: rest => (b, 0, { state with input := rest })
  | [], [] => (0, state.terminalError, state)

private def finishRune (state : RuneAdapter) (bytes : List Nat) : Nat × Nat × Nat × RuneAdapter :=
  let (r, width) := GoLean.Unicode.Utf8.decodeRune bytes
  (r, width, 0, { state with pending := state.pending ++ bytes.drop width, peek := -(r : Int)-1 })

private def gatherRune (state : RuneAdapter) (bytes : List Nat) :
    Nat → Nat × Nat × Nat × RuneAdapter
  | 0 => finishRune state bytes
  | fuel+1 =>
    if GoLean.Unicode.Utf8.fullRune bytes then finishRune state bytes
    else
      let (b, err, next) := adapterReadByte state
      if err == 1 then finishRune next bytes
      else if err != 0 then (0, 0, err, next)
      else gatherRune next (bytes ++ [b]) fuel

/-- Go 1.27.0 fmt/scan.go:330–367. An unread rune is replayed with
the UTF-8 width of its code point, even when the first read was malformed. -/
def adapterReadRune (state : RuneAdapter) : Nat × Nat × Nat × RuneAdapter :=
  if state.peek ≥ 0 then
    let r := state.peek.toNat
    let width := if r < 128 then 1 else if r < 2048 then 2 else if r < 65536 then 3 else 4
    (r, width, 0, { state with peek := -state.peek-1 })
  else
    let (b, err, next) := adapterReadByte state
    if err != 0 then (0, 0, err, next) else gatherRune next [b] 3

/-- Go 1.27.0 fmt/scan.go:369–377. -/
def adapterUnreadRune (state : RuneAdapter) : Bool × RuneAdapter :=
  if state.peek ≥ 0 then (false, state) else (true, { state with peek := -state.peek-1 })

theorem adapterReadByte_pending (state : RuneAdapter) (b : Nat) (rest : List Nat) :
    adapterReadByte { state with pending := b :: rest } =
      (b, 0, { state with pending := rest }) := rfl

theorem adapterReadRune_replay (state : RuneAdapter) :
    (adapterReadRune { state with peek := 0xfffd }).2.1 = 3 := by simp [adapterReadRune]

theorem adapterUnreadRune_twice (state : RuneAdapter) :
    (adapterUnreadRune (adapterUnreadRune state).2).1 = false := by
  by_cases h : state.peek ≥ 0
  · simp [adapterUnreadRune, h]
  · have opposite : 1 ≤ -state.peek := by omega
    simp [adapterUnreadRune, h, opposite]

end GoLean.Fmt
