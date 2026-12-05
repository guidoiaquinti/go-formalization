import GoLean.Text.Scanner.Digits

namespace GoLean.Text.Scanner

private def report (s : RuneLookahead) (code : Nat) : RuneLookahead :=
  { s with errorLog := s.errorLog ++ [code] }

private def takeEscapeDigits (s : RuneLookahead) (base : Int) (n : Nat) : RuneLookahead :=
  let (next, failed) := scanDigits s base n
  if failed then report next 3 else next

/-- Go 1.27.0 text/scanner/scanner.go:559–577. The rune source starts
immediately after the consumed backslash. -/
def scanEscape (s : RuneLookahead) (quote : Int) : RuneLookahead :=
  let next := readRune s
  let ch := next.cached
  if ch == quote || [97,98,102,110,114,116,118,92].contains ch then readRune next
  else if ch >= 48 && ch <= 55 then takeEscapeDigits next 8 3
  else if ch == 120 then takeEscapeDigits (readRune next) 16 2
  else if ch == 117 then takeEscapeDigits (readRune next) 16 4
  else if ch == 85 then takeEscapeDigits (readRune next) 16 8
  else report next 3

private def quoted (s : RuneLookahead) (quote : Int) (count : Nat) :
    Nat → Nat × RuneLookahead
  | 0 => (count,s)
  | fuel+1 =>
    if s.cached == quote then (count,s)
    else if s.cached == 10 || s.cached < 0 then (count,report s 4)
    else
      let next := if s.cached == 92 then scanEscape s quote else readRune s
      quoted next quote (count+1) fuel

/-- Go 1.27.0 text/scanner/scanner.go:579–594. A complete or incomplete
escape is counted as one character; the source starts after the quote. -/
def scanString (s : RuneLookahead) (quote : Int) : Nat × RuneLookahead :=
  quoted (readRune s) quote 0 (s.input.length+1)

private def raw (s : RuneLookahead) : Nat → RuneLookahead
  | 0 => s
  | fuel+1 =>
    if s.cached == 96 then s
    else if s.cached < 0 then report s 4
    else raw (readRune s) fuel

/-- Go 1.27.0 text/scanner/scanner.go:596–605. -/
def scanRawString (s : RuneLookahead) : RuneLookahead :=
  raw (readRune s) (s.input.length+1)

/-- Go 1.27.0 text/scanner/scanner.go:607–611. -/
def scanChar (s : RuneLookahead) : RuneLookahead :=
  let (count,next) := scanString s 39
  if count == 1 then next else report next 5

private def lineComment (s : RuneLookahead) : Nat → RuneLookahead
  | 0 => s
  | fuel+1 =>
    if s.cached == 10 || s.cached < 0 then s
    else lineComment (readRune s) fuel

private def blockComment (s : RuneLookahead) : Nat → RuneLookahead
  | 0 => s
  | fuel+1 =>
    if s.cached < 0 then report s 6
    else
      let next := readRune s
      if s.cached == 42 && next.cached == 47 then readRune next
      else blockComment next fuel

/-- Go 1.27.0 text/scanner/scanner.go:613–640. The source starts after
the second delimiter rune. The block form reads past its closing slash. -/
def scanComment (s : RuneLookahead) (delimiter : Int) : RuneLookahead :=
  if delimiter == 47 then lineComment (readRune s) (s.input.length+1)
  else blockComment (readRune s) (s.input.length+1)

theorem scanEscape_empty : (scanEscape ⟨0,[],0,0,[]⟩ 34).errorLog = [3] := rfl
theorem scanString_empty : (scanString ⟨0,[],0,0,[]⟩ 34).2.errorLog = [4] := rfl
theorem scanRawString_empty : (scanRawString ⟨0,[],0,0,[]⟩).errorLog = [4] := rfl
theorem scanChar_empty : (scanChar ⟨0,[],0,0,[]⟩).errorLog = [4,5] := rfl
theorem scanComment_emptyBlock : (scanComment ⟨0,[],0,0,[]⟩ 42).errorLog = [6] := rfl

end GoLean.Text.Scanner
