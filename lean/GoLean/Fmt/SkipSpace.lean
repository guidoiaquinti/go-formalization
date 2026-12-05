import GoLean.Fmt.ScannerClasses

namespace GoLean.Fmt

/-- Go 1.27.0 fmt/scan.go:420–444 on a string-backed reader.
CR lookahead does not advance the unread input. A consumed newline
can both terminate the scanner and report an unexpected-newline error. -/
def ssSkipSpace (data : List Nat) (space ends atEOF : Bool) :
    Nat → Bool × Nat × List Nat × Bool
  | 0 => (false, 0, data, atEOF)
  | fuel+1 =>
    if atEOF || data.isEmpty then (false, 0, data, true)
    else
      let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString data
      let rest := data.drop width
      if rune == 10 && !space then (true, 1, rest, ends)
      else if scanIsSpace rune then
        let (failed, count, unread, eof) := ssSkipSpace rest space ends (ends && rune == 10) fuel
        (failed, count+1, unread, eof)
      else (false, 0, data, false)

theorem ssSkipSpace_limit (data : List Nat) (space ends atEOF : Bool) :
    ssSkipSpace data space ends atEOF 0 = (false, 0, data, atEOF) := rfl

theorem ssSkipSpace_newline_error (ends : Bool) :
    ssSkipSpace [10] false ends false 1 = (true, 1, [], ends) := rfl

/-- Go 1.27.0 fmt/scan.go:944–950. Outcomes distinguish success,
direct EOF, unexpected newline, and a missing literal percent. -/
def ssScanPercent (data : List Nat) (space ends eof : Bool) (limit : Nat) :
    Nat × Nat × List Nat × Bool :=
  let (failed, count, rest, stopped) := ssSkipSpace data space ends eof limit
  if failed then (2, count, rest, stopped)
  else if stopped || count ≥ limit then (1, count, rest, stopped)
  else
    match rest with
    | 37 :: suffix => (0, count+1, suffix, false)
    | _ => (3, count, rest, false)

theorem ssScanPercent_limit (data : List Nat) (space ends eof : Bool) :
    ssScanPercent data space ends eof 0 = (1, 0, data, eof) := by
  simp [ssScanPercent, ssSkipSpace]

theorem ssScanPercent_literal :
    ssScanPercent [37, 37] false false false 2 = (0, 1, [37], false) := rfl

end GoLean.Fmt
