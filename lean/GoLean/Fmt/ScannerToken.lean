import GoLean.Fmt.SkipSpace
import GoLean.Fmt.BufferWrite

namespace GoLean.Fmt

private def collectToken (predicate : Nat → Bool) (data token : List Nat)
    (ends eof : Bool) : Nat → Nat × List Nat × List Nat × Bool
  | 0 => (0, token, data, eof)
  | fuel+1 =>
    if eof || data.isEmpty then (0, token, data, true)
    else
      let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString data
      if predicate rune then
        let (count, next, rest, done) := collectToken predicate (data.drop width)
          (bufferWriteRune token rune) ends (ends && rune == 10) fuel
        (count+1, next, rest, done)
      else (0, token, data, false)

/-- Go 1.27.0 fmt/scan.go:446–464, with a string-backed rune reader.
The failure field stands for the unexpected-newline scanError. -/
def ssToken (data token : List Nat) (limit : Nat) (skip space ends eof : Bool)
    (predicate : Nat → Bool) : Bool × Nat × List Nat × List Nat × Bool :=
  let (failed, skipped, rest, eof) :=
    if skip then ssSkipSpace data space ends eof limit else (false, 0, data, eof)
  if failed then (true, skipped, token, rest, eof)
  else
    let (count, next, unread, done) := collectToken predicate rest token ends eof (limit-skipped)
    (false, skipped+count, next, unread, done)

/-- Go 1.27.0 fmt/scan.go:247–261. Clearing the buffer and replacing
a nil predicate happen before the call that can report scanError. -/
def ssPublicToken (data : List Nat) (limit : Nat) (skip space ends eof : Bool)
    (predicate : Option (Nat → Bool)) : Bool × Nat × List Nat × List Nat × Bool :=
  ssToken data [] limit skip space ends eof (predicate.getD fun rune => scanNotSpace rune)

theorem ssToken_limit (data token : List Nat) (space ends eof : Bool) (predicate : Nat → Bool) :
    ssToken data token 0 false space ends eof predicate = (false, 0, token, data, eof) := rfl

theorem ssPublicToken_limit (data : List Nat) (space ends eof : Bool)
    (predicate : Option (Nat → Bool)) :
    ssPublicToken data 0 false space ends eof predicate = (false, 0, [], data, eof) := rfl

end GoLean.Fmt
