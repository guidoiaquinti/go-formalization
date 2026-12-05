import GoLean.Fmt.ScannerClasses

namespace GoLean.Fmt

structure AdvanceState where
  input : List Nat
  count : Nat
  remaining : Nat
  eof : Bool

private def advanceRead (s : AdvanceState) : Option Nat × AdvanceState :=
  if s.eof || s.remaining == 0 then (none, s)
  else if s.input.isEmpty then (none, { s with eof := true })
  else
    let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString s.input
    (some rune, { s with
      input := s.input.drop width
      count := s.count+1
      remaining := s.remaining-1 })

private def formatRunes (format : List Nat) : Nat → List (Nat × Nat)
  | 0 => []
  | fuel+1 =>
    if format.isEmpty then []
    else
      let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString format
      (rune, width) :: formatRunes (format.drop width) fuel

private def advanceInputSpaces (s : AdvanceState) :
    Nat → Option Nat × AdvanceState × AdvanceState
  | 0 => (none, s, s)
  | fuel+1 =>
    let (rune, next) := advanceRead s
    if rune.any (fun r => scanIsSpace r && r != 10) then
      advanceInputSpaces next fuel
    else (rune, s, next)

private def advanceNewlines (s : AdvanceState) : Nat → Except (String × AdvanceState) AdvanceState
  | 0 => .ok s
  | n+1 =>
    let (rune, _, after) := advanceInputSpaces s (s.remaining+1)
    if rune.isNone || rune == some 10 then advanceNewlines after n
    else .error ("newline in format does not match input", after)

private def advanceTrailing (s : AdvanceState) (newlines : Nat) :
    Except (String × AdvanceState) AdvanceState :=
  let (first, next) := advanceRead s
  if newlines == 0 && first.any (fun r => !scanIsSpace r) then
    .error ("expected space in input to match format", next)
  else if newlines == 0 && first == some 10 then
    .error ("newline in input does not match format", next)
  else if first.any (fun r => scanIsSpace r && r != 10) then
    let (rune, before, after) := advanceInputSpaces next (next.remaining+1)
    .ok (if rune.isNone then after else before)
  else .ok (if first.isNone then next else s)

private def advanceLoop (s : AdvanceState) (offset : Nat) (format : List (Nat × Nat)) :
    Nat → Except (String × AdvanceState) (Int × AdvanceState)
  | 0 => .ok (offset, s)
  | fuel+1 => do
    match format with
    | [] => return (offset, s)
    | (rune, width) :: rest =>
      if scanIsSpace rune then
        let whitespace := format.takeWhile (fun x => scanIsSpace x.1)
        let newlines := (whitespace.filter (fun x => x.1 == 10)).length
        let trailing := whitespace.getLast?.any (fun x => x.1 != 10)
        let next ← advanceNewlines s newlines
        let next ← if trailing then advanceTrailing next newlines else pure next
        advanceLoop next (offset + (whitespace.map Prod.snd).sum)
          (format.drop whitespace.length) fuel
      else
        if rune == 37 && rest.isEmpty then
          throw ("missing verb: % at end of format string", s)
        if rune == 37 && rest.head?.map Prod.fst != some 37 then return (offset, s)
        let (actual, next) := advanceRead s
        if actual.isNone then throw ("unexpected EOF", next)
        if actual != some rune then return (-1, s)
        if rune == 37 then advanceLoop next (offset+2) (rest.drop 1) fuel
        else advanceLoop next (offset+width) rest fuel

/-- Go 1.27.0 fmt/scan.go:1100–1177. String-backed formatted scanning.
The result preserves byte offsets separately from consumed rune counts. -/
def ssAdvance (s : AdvanceState) (format : List Nat) :
    Except (String × AdvanceState) (Int × AdvanceState) :=
  advanceLoop s 0 (formatRunes format format.length) (format.length+1)

theorem ssAdvance_empty (s : AdvanceState) : ssAdvance s [] = .ok (0, s) := rfl
theorem ssAdvance_verb (s : AdvanceState) : ssAdvance s [37, 100] = .ok (0, s) := rfl

end GoLean.Fmt
