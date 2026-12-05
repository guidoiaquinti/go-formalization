import GoLean.Bufio.ScanLines

namespace GoLean.Bufio

structure ScannerConfig where
  reader : Nat
  split : Nat
  maxTokenSize : Int
  token : ScanSlice
  buffer : ScanSlice
  start : Nat
  finish : Nat
  error : Nat
  empties : Nat
  scanCalled : Bool
  done : Bool

private def nilSlice : ScanSlice := ⟨none, 0⟩

/-- Go 1.27.0 src/bufio/scan.go:87–95. Install the supplied reader,
the ScanLines splitter (token 1), and the 64 KiB default maximum. -/
def newScanner (reader : Nat) : ScannerConfig :=
  ⟨reader, 1, 65536, nilSlice, nilSlice, 0, 0, 0, 0, false, false⟩

theorem newScanner_defaults (reader : Nat) :
    (newScanner reader).reader = reader ∧
    (newScanner reader).split = 1 ∧ (newScanner reader).maxTokenSize = 65536 :=
  ⟨rfl, rfl, rfl⟩

/-- Go 1.27.0 src/bufio/scan.go:275–281. The installed slice spans its
whole backing capacity. Panicking configuration changes nothing. -/
def scannerBuffer (s : ScannerConfig) (buffer : ScanSlice) (maximum : Int) :
    Bool × ScannerConfig :=
  if s.scanCalled then (true, s)
  else (false, {s with
    buffer := {buffer with length := (buffer.storage.getD []).length}
    maxTokenSize := maximum})

theorem scannerBuffer_started (s : ScannerConfig) (buffer : ScanSlice) (maximum : Int)
    (started : s.scanCalled = true) :
    scannerBuffer s buffer maximum = (true, s) := by
  simp [scannerBuffer, started]

/-- Go 1.27.0 src/bufio/scan.go:287–292. Replace the splitter before
Scan, including a nil function value, without invoking it. -/
def scannerSplit (s : ScannerConfig) (callback : Nat) : Bool × ScannerConfig :=
  if s.scanCalled then (true, s) else (false, {s with split := callback})

theorem scannerSplit_started (s : ScannerConfig) (callback : Nat) (started : s.scanCalled = true) :
    scannerSplit s callback = (true, s) := by
  simp [scannerSplit, started]

/-- Go 1.27.0 src/bufio/scan.go:108. The token is an unchanged borrowed view. -/
def scannerBytes (s : ScannerConfig) : ScanSlice := s.token

theorem scannerBytes_token (s : ScannerConfig) : scannerBytes s = s.token := rfl

/-- Go 1.27.0 src/bufio/scan.go:114. A Go string contains the current
token bytes and retains those bytes independently of later mutations. -/
def scannerText (s : ScannerConfig) : List Nat := s.token.bytes

theorem scannerText_bytes (s : ScannerConfig) :
    scannerText s = (scannerBytes s).bytes := rfl

/-- Go 1.27.0 src/bufio/scan.go:98–103. Error token 1 denotes io.EOF. -/
def scannerErr (s : ScannerConfig) : Nat := if s.error = 1 then 0 else s.error

theorem scannerErr_EOF (s : ScannerConfig) (eof : s.error = 1) :
    scannerErr s = 0 := by simp [scannerErr, eof]

end GoLean.Bufio
