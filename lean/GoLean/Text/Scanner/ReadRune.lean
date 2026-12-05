import GoLean.Unicode.Utf8.DecodeRune
import GoLean.Unicode.Utf8.FullRune

namespace GoLean.Text.Scanner

structure RuneReader where
  buffer : List Nat
  cursor : Nat
  offset : Nat
  remainder : List Nat
  chunk : Nat
  failAtEnd : Bool
  tokenPosition : Int
  tokenEnd : Int
  tokenBuffer : List Nat
  line : Nat
  column : Nat
  previousLine : Nat
  width : Nat
  errors : List Nat := []

private def report (s : RuneReader) (code : Nat) : RuneReader :=
  { s with tokenEnd := Int.ofNat s.cursor - Int.ofNat s.width, errors := s.errors ++ [code] }

private def refill (s : RuneReader) : Bool × RuneReader :=
  let unread := s.buffer.drop s.cursor
  let token := if s.tokenPosition >= 0 then
    s.tokenBuffer ++ (s.buffer.drop s.tokenPosition.toNat).take (s.cursor - s.tokenPosition.toNat)
    else s.tokenBuffer
  let requested := min s.chunk (1024 - unread.length)
  let data := s.remainder.take requested
  let failed := s.remainder.isEmpty && s.failAtEnd
  let next := { s with buffer := unread ++ data, cursor := 0, offset := s.offset+s.cursor,
                        remainder := s.remainder.drop requested, tokenBuffer := token,
                        tokenPosition := if s.tokenPosition >= 0 then 0 else s.tokenPosition }
  (s.remainder.isEmpty,if failed then report { next with failAtEnd := false } 3 else next)

private def prepare (s : RuneReader) : Nat → RuneReader
  | 0 => s
  | fuel+1 =>
    let unread := s.buffer.drop s.cursor
    if unread.length >= 4 || GoLean.Unicode.Utf8.fullRune unread then s
    else
      let (stop,next) := refill s
      if stop then next else prepare next fuel

/-- Go 1.27.0 text/scanner/scanner.go:218–297. A finite source reads
positive chunks or returns EOF, with an optional one-shot error at exhaustion. -/
def scannerNext (s : RuneReader) : Int × RuneReader :=
  let lead := (s.buffer[s.cursor]?).getD 128
  let ready := if lead < 128 then s else prepare s (s.remainder.length+1)
  let unread := ready.buffer.drop ready.cursor
  if unread.isEmpty then
    (-1,{ ready with width := 0, column := ready.column + if ready.width > 0 then 1 else 0 })
  else
    let (ch,width) := GoLean.Unicode.Utf8.decodeRune unread
    let next := { ready with cursor := ready.cursor+width, width, column := ready.column+1 }
    if ch == 65533 && width == 1 then (Int.ofNat ch,report next 2)
    else if ch == 0 then (0,report next 1)
    else if ch == 10 then (10,{ next with line := next.line+1, previousLine := next.column, column := 0 })
    else (Int.ofNat ch,next)

theorem scannerNext_empty :
    (scannerNext ⟨[],0,0,[],1,false,-1,0,[],1,0,0,0,[]⟩).1 = -1 := rfl

end GoLean.Text.Scanner
