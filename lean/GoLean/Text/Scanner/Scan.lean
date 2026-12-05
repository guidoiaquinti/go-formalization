import GoLean.Text.Scanner.Identifier
import GoLean.Text.Scanner.QuotedTokens
import GoLean.Text.Scanner.ScanNumber

namespace GoLean.Text.Scanner

structure ScanOptions where
  mode : Nat
  whitespace : Nat
  predicate : Option (Int → Int → Bool)

private def skipWhitespace (s : RuneLookahead) (bits : Nat) : Nat → RuneLookahead
  | 0 => s
  | fuel+1 =>
    if s.cached ≥ 0 && s.cached < 64 && bits.testBit s.cached.toNat then
      skipWhitespace (readRune s) bits fuel
    else s

private def scanLoop (s : RuneLookahead) (opts : ScanOptions) :
    Nat → Int × RuneLookahead × RuneLookahead
  | 0 => (-1,s,s)
  | fuel+1 =>
    let start := skipWhitespace s opts.whitespace (s.input.length+1)
    let ch := start.cached
    if (isIdentRune opts.predicate ch 0).1 then
      if opts.mode.testBit 2 then (-2,start,(scanIdentifier opts.predicate start).1)
      else (ch,start,readRune start)
    else if isDecimal (BitVec.ofInt 32 ch) then
      if opts.mode.testBit 3 || opts.mode.testBit 4 then
        let (floating,next) := scanNumber start false (opts.mode.testBit 4)
        (if floating then -4 else -3,start,next)
      else (ch,start,readRune start)
    else if ch == -1 then (-1,start,start)
    else if ch == 34 && opts.mode.testBit 6 then (-6,start,readRune (scanString start 34).2)
    else if ch == 39 && opts.mode.testBit 5 then (-5,start,readRune (scanChar start))
    else if ch == 96 && opts.mode.testBit 7 then (-7,start,readRune (scanRawString start))
    else if ch == 46 then
      let next := readRune start
      if isDecimal (BitVec.ofInt 32 next.cached) && opts.mode.testBit 4 then
        let (_,next) := scanNumber next true true
        (-4,start,next)
      else (ch,start,next)
    else if ch == 47 then
      let next := readRune start
      if (next.cached == 47 || next.cached == 42) && opts.mode.testBit 8 then
        let after := scanComment next next.cached
        if opts.mode.testBit 9 then scanLoop after opts fuel
        else (-8,start,after)
      else (ch,start,next)
    else (ch,start,readRune start)

/-- Go 1.27.0 text/scanner/scanner.go:646–744. Starting and ending rune
states identify the token span, excluding the terminating lookahead. -/
def scan (s : RuneLookahead) (opts : ScanOptions) : Int × RuneLookahead × RuneLookahead :=
  let initial := peek s
  scanLoop initial opts (initial.input.length+1)

theorem scan_eof :
    (scan ⟨-1,[],0,0,[]⟩ ⟨0,0,some (fun _ _ => true)⟩).1 = -1 := rfl

end GoLean.Text.Scanner
