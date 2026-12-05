import GoLean.Fmt.ScannerClasses
import GoLean.Fmt.BufferWrite

namespace GoLean.Fmt

structure RuneState where
  count : Int
  limit : Int
  atEOF : Bool
  newlineEnds : Bool
  reads : Nat := 0
  unreads : Nat := 0

/-- Error tags are success, EOF, and a distinct reader error. -/
structure RuneReply where
  rune : Int
  width : Nat
  error : Nat

/-- Go 1.27.0 fmt/scan.go:183–199. -/
def ssReadRune (state : RuneState) (reply : RuneReply) : RuneReply × RuneState :=
  if state.atEOF || state.count ≥ state.limit then (⟨0, 0, 1⟩, state)
  else
    let next := { state with reads := state.reads + 1 }
    (reply, if reply.error == 0 then
      { next with count := state.count + 1, atEOF := state.newlineEnds && reply.rune == 10 }
      else { next with atEOF := reply.error == 1 })

/-- Go 1.27.0 fmt/scan.go:232–237. The delegated unread error is discarded. -/
def ssUnreadRune (state : RuneState) : RuneState :=
  { state with count := state.count - 1, atEOF := false, unreads := state.unreads + 1 }

/-- The second field distinguishes normal return (0), scanError carrying
a reader error (1), scanError wrapping unexpected EOF (2), and direct EOF (3). -/
def ssGetRune (state : RuneState) (reply : RuneReply) : Int × Nat × RuneState :=
  let (result, next) := ssReadRune state reply
  if result.error == 1 then (-1, 0, next)
  else if result.error != 0 then (0, 1, next)
  else (result.rune, 0, next)

def ssMustReadRune (state : RuneState) (reply : RuneReply) : Int × Nat × RuneState :=
  let (rune, panic, next) := ssGetRune state reply
  if panic == 0 && rune == -1 then (0, 2, next) else (rune, panic, next)

def ssNotEOF (state : RuneState) (reply : RuneReply) : Nat × RuneState :=
  let (rune, panic, next) := ssGetRune state reply
  if panic != 0 then (panic, next)
  else if rune == -1 then (3, next)
  else (0, ssUnreadRune next)

/-- Go 1.27.0 fmt/scan.go:479–495. The token is passed separately from the reader state. -/
def ssConsume (state : RuneState) (reply : RuneReply) (allowed : List Nat)
    (accept : Bool) (token : List Nat) : Bool × Nat × RuneState × List Nat :=
  let (rune, panic, next) := ssGetRune state reply
  if panic != 0 || rune == -1 then (false, panic, next, token)
  else if scanIndexRune allowed rune ≥ 0 then
    (true, 0, next, if accept then bufferWriteRune token rune else token)
  else (false, 0, if accept then ssUnreadRune next else next, token)

/-- Go 1.27.0 fmt/scan.go:497–503. -/
def ssPeek (state : RuneState) (reply : RuneReply) (allowed : List Nat) :
    Bool × Nat × RuneState :=
  let (rune, panic, next) := ssGetRune state reply
  if panic != 0 || rune == -1 then (false, panic, next)
  else (scanIndexRune allowed rune ≥ 0, 0, ssUnreadRune next)

/-- Go 1.27.0 fmt/scan.go:515–517. -/
def ssAccept (state : RuneState) (reply : RuneReply) (allowed token : List Nat) :
    Bool × Nat × RuneState × List Nat :=
  ssConsume state reply allowed true token

theorem ssConsume_no_append (state : RuneState) (reply : RuneReply) (allowed token : List Nat) :
    (ssConsume state reply allowed false token).2.2.2 = token := by
  unfold ssConsume
  split
  split
  · rfl
  · split <;> rfl

theorem ssPeek_eof (state : RuneState) (reply : RuneReply) (allowed : List Nat)
    (eof : state.atEOF = true) :
    (ssPeek state reply allowed).1 = false ∧ (ssPeek state reply allowed).2.2.unreads = state.unreads := by
  simp [ssPeek, ssGetRune, ssReadRune, eof]

theorem ssAccept_eof (state : RuneState) (reply : RuneReply) (allowed token : List Nat)
    (eof : state.atEOF = true) :
    (ssAccept state reply allowed token).1 = false ∧
      (ssAccept state reply allowed token).2.2.2 = token := by
  simp [ssAccept, ssConsume, ssGetRune, ssReadRune, eof]

theorem ssReadRune_limit (state : RuneState) (reply : RuneReply)
    (limit : state.count ≥ state.limit) :
    (ssReadRune state reply).2.reads = state.reads := by
  simp [ssReadRune, limit]

theorem ssUnreadRune_reset (state : RuneState) :
    (ssUnreadRune state).atEOF = false ∧ (ssUnreadRune state).count = state.count - 1 :=
  ⟨rfl, rfl⟩

theorem ssGetRune_eof (state : RuneState) (reply : RuneReply) (eof : state.atEOF = true) :
    (ssGetRune state reply).1 = -1 := by simp [ssGetRune, ssReadRune, eof]

theorem ssMustReadRune_eof (state : RuneState) (reply : RuneReply) (eof : state.atEOF = true) :
    (ssMustReadRune state reply).2.1 = 2 := by
  simp [ssMustReadRune, ssGetRune, ssReadRune, eof]

theorem ssNotEOF_eof (state : RuneState) (reply : RuneReply) (eof : state.atEOF = true) :
    (ssNotEOF state reply).1 = 3 := by simp [ssNotEOF, ssGetRune, ssReadRune, eof]

end GoLean.Fmt
