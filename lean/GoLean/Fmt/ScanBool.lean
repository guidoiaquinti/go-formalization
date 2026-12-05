import GoLean.Fmt.ScannerBase

namespace GoLean.Fmt

private def skipBoolSpace (data : List Nat) : Nat → Nat × List Nat
  | 0 => (0, data)
  | fuel+1 =>
    let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString data
    if scanIsSpace rune then
      let (count, rest) := skipBoolSpace (data.drop width) fuel
      (count+1, rest)
    else (0, data)

private def boolSuffix (data : List Nat) (expected : List Nat) :
    Bool × List Nat × List Nat × Bool :=
  match expected with
  | [] => (true, [], data, false)
  | c :: tail =>
    match data with
    | [] => (false, [], [], true)
    | next :: rest =>
      if next == c || next + 32 == c then
        let (ok, accepted, unread, eof) := boolSuffix rest tail
        (ok, next :: accepted, unread, eof)
      else (false, [], data, false)

/-- Go 1.27.0 fmt/scan.go:531–556. Models a string-backed scanner in
newline-as-space mode without an argument limit. Tags denote success,
direct EOF, invalid verb, and invalid boolean suffix. -/
def ssScanBool (data : List Nat) (verb : Int) :
    Nat × Bool × Nat × List Nat × List Nat × Bool :=
  let (spaces, rest) := skipBoolSpace data data.length
  if rest.isEmpty then (1, false, spaces, [], rest, true)
  else if verb != 116 && verb != 118 then (2, false, spaces, [], rest, false)
  else
    let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString rest
    let rest := rest.drop width
    let suffix :=
      if rune == 116 || rune == 84 then [114,117,101]
      else if rune == 102 || rune == 70 then [97,108,115,101]
      else []
    if suffix.isEmpty then (0, rune == 49, spaces+1, [], rest, false)
    else
      let (ok, accepted, unread, eof) := boolSuffix rest suffix
      if ok || accepted.isEmpty then
        (0, rune == 116 || rune == 84, spaces+1+accepted.length, accepted, unread, eof)
      else (3, false, spaces+1+accepted.length, accepted, unread, eof)

theorem ssScanBool_empty (verb : Int) :
    ssScanBool [] verb = (1, false, 0, [], [], true) := rfl

theorem ssScanBool_unknown_consumed :
    ssScanBool [63, 33] 116 = (0, false, 1, [], [33], false) := rfl

end GoLean.Fmt
