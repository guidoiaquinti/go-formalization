import GoLean.Bufio.ScannerConfig

namespace GoLean.Bufio

/-- Go 1.27.0 src/bufio/scan.go:257–261. A saved non-EOF
error takes precedence over any later error. -/
def scannerSetErr (s : ScannerConfig) (err : Nat) : ScannerConfig :=
  if s.error = 0 || s.error = 1 then {s with error := err} else s

theorem scannerSetErr_sticky (s : ScannerConfig) (err : Nat)
    (nonzero : s.error ≠ 0) (notEOF : s.error ≠ 1) : scannerSetErr s err = s := by
  simp [scannerSetErr, nonzero, notEOF]

/-- Go 1.27.0 src/bufio/scan.go:243–254. Advance only within the
unprocessed interval and distinguish negative and excessive counts. -/
def scannerAdvance (s : ScannerConfig) (n : Int) : Bool × ScannerConfig :=
  if n < 0 then (false, scannerSetErr s 4)
  else if s.finish - s.start < n.toNat then (false, scannerSetErr s 5)
  else (true, {s with start := s.start + n.toNat})

theorem scannerAdvance_legal (s : ScannerConfig) (n : Int)
    (nonnegative : 0 ≤ n) (fits : n.toNat ≤ s.finish - s.start) :
    scannerAdvance s n = (true, {s with start := s.start + n.toNat}) := by
  simp [scannerAdvance, Int.not_lt.mpr nonnegative, Nat.not_lt.mpr fits]

structure ScannerLoop where
  config : ScannerConfig
  source : List Nat
  chunk : Nat
  idle : Nat
  terminal : Nat
  splitMode : Nat
  readCalls : List Nat
  splitCalls : List (Bool × List Nat)

private def unread (s : ScannerConfig) : ScanSlice :=
  ⟨s.buffer.storage.map (·.drop s.start), s.finish-s.start⟩

private def noToken : ScanSlice := ⟨none, 0⟩
private def fixedToken : ScanSlice := ⟨some [255], 1⟩

private def invokeSplit (mode : Nat) (input : ScanSlice) (eof : Bool) :
    Int × ScanSlice × Nat :=
  match mode with
  | 0 => match scanLines input eof with
    | .ok (advance, token) => (advance, token, 0)
    | .error _ => (0, noToken, 2)
  | 1 => (0, noToken, 0)
  | 2 => (0, fixedToken, 8)
  | 3 => (0, noToken, 8)
  | 4 => (0, noToken, 2)
  | 5 => (-1, noToken, 0)
  | 6 => (input.length + 1, noToken, 0)
  | 7 => (0, ⟨some [], 0⟩, 0)
  | _ => (if input.length > 0 then 1 else 0,
    if input.length > 0 then {input with length := 1} else noToken, 0)

private def sourceRead (s : ScannerLoop) : ScannerLoop :=
  let c := s.config
  let room := c.buffer.length - c.finish
  let waited := min s.idle 101
  let s := {s with idle := s.idle - waited, readCalls := s.readCalls ++ List.replicate waited room}
  if waited = 101 then {s with config := scannerSetErr c 7}
  else if s.source.isEmpty && s.terminal = 3 then
    {s with
      config := scannerSetErr c 7
      readCalls := s.readCalls ++ List.replicate (101 - waited) room}
  else
    let s := {s with readCalls := s.readCalls ++ [room]}
    if s.source.isEmpty && (s.terminal = 4 || s.terminal = 5) then
      {s with config := scannerSetErr c 6}
    else
      let delivered := s.source.take (min room s.chunk)
      let left := s.source.drop delivered.length
      let terminalError :=
        if left.isEmpty && s.terminal = 2 then 2
        else if left.isEmpty && (s.terminal = 1 || delivered.isEmpty) then 1
        else 0
      let storage := c.buffer.storage.getD []
      let updated := storage.take c.finish ++ delivered ++ storage.drop (c.finish+delivered.length)
      let c := {c with
        finish := c.finish + delivered.length
        buffer := {c.buffer with storage := some updated}}
      let c := if terminalError ≠ 0 then scannerSetErr c terminalError
        else if delivered.isEmpty then c else {c with empties := 0}
      {s with config := c, source := left}

private def prepareRead (s : ScannerLoop) : Bool × ScannerLoop :=
  let c := s.config
  let c := if c.start > 0 && (c.finish = c.buffer.length || c.start > c.buffer.length / 2) then
    let live := (unread c).bytes
    let storage := c.buffer.storage.getD []
    {c with
      start := 0
      finish := live.length
      buffer := {c.buffer with storage := some (live ++ storage.drop live.length)}}
    else c
  if c.finish ≠ c.buffer.length then (true, sourceRead {s with config := c})
  else if (c.buffer.length : Int) ≥ c.maxTokenSize then
    (false, {s with config := scannerSetErr c 3})
  else
    let size := min c.maxTokenSize.toNat (if c.buffer.length = 0 then 4096 else 2*c.buffer.length)
    let live := (unread c).bytes
    let c := {c with
      start := 0
      finish := live.length
      buffer := ⟨some (live ++ List.replicate (size-live.length) 0), size⟩}
    (true, sourceRead {s with config := c})

private def scannerLoop (s : ScannerLoop) : Nat → Nat × ScannerLoop
  | 0 => (0, s)
  | fuel + 1 => Id.run do
    let mut c := s.config
    let mut s := s
    if c.start < c.finish || c.error ≠ 0 then
      let bytes := unread c
      let eof : Bool := c.error ≠ 0
      let (advance, token, err) := invokeSplit s.splitMode bytes eof
      s := {s with splitCalls := s.splitCalls ++ [(eof, bytes.bytes)]}
      if err = 8 then
        return (if token.storage.isSome then 1 else 0, {s with config := {c with token := token, done := true}})
      if err ≠ 0 then return (0, {s with config := scannerSetErr c err})
      let (valid, next) := scannerAdvance c advance
      if !valid then return (0, {s with config := next})
      c := {next with token := token}
      if token.storage.isSome then
        c := {c with empties := if c.error = 0 || advance > 0 then 0 else c.empties + 1}
        return (if c.empties > 100 then 2 else 1, {s with config := c})
    if c.error ≠ 0 then
      return (0, {s with config := {c with start := 0, finish := 0}})
    let (ok, next) := prepareRead {s with config := c}
    if ok then return scannerLoop next fuel else return (0, next)

/-- Go 1.27.0 src/bufio/scan.go:139–240. Reproduce buffer shifts and
bounded growth, read retries and split handling. Callback scripts cover
the built-in line splitter and fixture outcomes. Status 2 is the empty-token panic. -/
def scannerScan (s : ScannerLoop) : Nat × ScannerLoop :=
  if s.config.done then (0, s)
  else scannerLoop {s with config := {s.config with scanCalled := true}} (s.source.length + 4)

theorem scannerScan_done (s : ScannerLoop) (done : s.config.done = true) :
    scannerScan s = (0, s) := by simp [scannerScan, done]

end GoLean.Bufio
