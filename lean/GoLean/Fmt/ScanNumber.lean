import GoLean.Fmt.ScannerClasses
import GoLean.Fmt.BufferWrite

namespace GoLean.Fmt

private def scanDigits (allowed data token : List Nat) (limit : Nat) :
    Nat × List Nat × List Nat × Bool :=
  match limit with
  | 0 => (0, token, data, false)
  | remaining+1 =>
    if data.isEmpty then (0, token, data, true)
    else
      let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString data
      if scanIndexRune allowed rune < 0 then (0, token, data, false)
      else
        let (count, nextToken, unread, eof) :=
          scanDigits allowed (data.drop width) (bufferWriteRune token rune) remaining
        (count+1, nextToken, unread, eof)

/-- Go 1.27.0 fmt/scan.go:588–599. Error tags encode success, direct EOF,
and scanError("expected integer"). The scanner starts before EOF. -/
def ssScanNumber (allowed data token : List Nat) (limit : Nat) (haveDigits : Bool) :
    Nat × Nat × List Nat × List Nat × Bool :=
  let (count, nextToken, unread, eof) := scanDigits allowed data token limit
  let tag := if haveDigits || count != 0 then 0
    else if limit == 0 || data.isEmpty then 1 else 2
  (tag, count, nextToken, unread, eof)

theorem ssScanNumber_limit (allowed data token : List Nat) :
    ssScanNumber allowed data token 0 false = (1, 0, token, data, false) := rfl

theorem ssScanNumber_already_has_digits (allowed data token : List Nat) :
    ssScanNumber allowed data token 0 true = (0, 0, token, data, false) := rfl

end GoLean.Fmt
