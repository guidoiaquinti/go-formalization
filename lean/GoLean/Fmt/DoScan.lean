import GoLean.Fmt.ScannerToken
import GoLean.Unicode.Utf8.DecodeRune

namespace GoLean.Fmt

inductive ScanWordTarget where
  | text
  | bytes
  | nonPointer
  | unsupportedPointer

abbrev ScanWords := List (List Nat) × Option String

private def scanLineEnd (input : List Nat) (eof : Bool) : Option String :=
  if eof then none
  else
    let (_, _, unread, stopped) := ssSkipSpace input false true false (input.length+1)
    if stopped || unread.isEmpty then none else some "expected newline"

/-- Go 1.27.0 fmt/scan.go:1070–1088. Models default token scanning for
string and byte-slice destinations and the two sampled invalid operands. -/
def ssDoScan (input : List Nat) (line : Bool) (targets : List ScanWordTarget) : ScanWords :=
  let rec scan (input : List Nat) (eof : Bool) (values : List (List Nat)) :
      List ScanWordTarget → ScanWords
    | [] => (values.reverse, if line then scanLineEnd input eof else none)
    | target :: rest =>
      match target with
      | .nonPointer => (values.reverse, some "type not a pointer: int")
      | .unsupportedPointer => (values.reverse, some "can't scan type: *struct {}")
      | _ =>
        let cap := input.length+1
        let (failed, skipped, unread, stopped) := ssSkipSpace input (!line) line eof cap
        if failed then (values.reverse, some "unexpected newline")
        else if stopped || skipped ≥ cap then (values.reverse, some "EOF")
        else
          let (_, _, token, after, finished) := ssToken unread [] (cap-skipped) true (!line) line stopped
            (fun r => scanNotSpace r)
          scan after finished (token :: values) rest
  scan input false [] targets

/-- Go 1.27.0 fmt/scan.go:121–127 and 130–136. -/
def fscan (input : List Nat) (targets : List ScanWordTarget) : ScanWords :=
  ssDoScan input false targets

def fscanln (input : List Nat) (targets : List ScanWordTarget) : ScanWords :=
  ssDoScan input true targets

/-- Go 1.27.0 fmt/scan.go:99–101 and 105–107. String readers expose the same bytes. -/
def sscan (input : List Nat) (targets : List ScanWordTarget) : ScanWords := fscan input targets
def sscanln (input : List Nat) (targets : List ScanWordTarget) : ScanWords := fscanln input targets

/-- Go 1.27.0 fmt/scan.go:63–65 and 69–71. Model stdin through its bytes. -/
def scanStdin (input : List Nat) (targets : List ScanWordTarget) : ScanWords := fscan input targets
def scanlnStdin (input : List Nat) (targets : List ScanWordTarget) : ScanWords := fscanln input targets

theorem ssDoScan_no_targets (input : List Nat) : ssDoScan input false [] = ([], none) := rfl
theorem fscan_no_targets (input : List Nat) : fscan input [] = ([], none) := rfl
theorem fscanln_empty : fscanln [] [] = ([], none) := rfl
theorem sscan_no_targets (input : List Nat) : sscan input [] = ([], none) := rfl
theorem sscanln_empty : sscanln [] [] = ([], none) := rfl
theorem scanStdin_no_targets (input : List Nat) : scanStdin input [] = ([], none) := rfl
theorem scanlnStdin_empty : scanlnStdin [] [] = ([], none) := rfl

end GoLean.Fmt
