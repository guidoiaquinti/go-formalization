import GoLean.Text.Scanner.Digits

namespace GoLean.Text.Scanner

private def foldRune (ch : Int) : Int := (lower (BitVec.ofInt 32 ch)).toInt

private def report (s : RuneLookahead) (code : Nat) : RuneLookahead :=
  { s with errorLog := s.errorLog ++ [code] }

private def prefixCode (basePrefix : Int) : Nat :=
  if basePrefix == 120 then 1 else if basePrefix == 111 || basePrefix == 48 then 2
  else if basePrefix == 98 then 3 else 0

/-- Go 1.27.0 text/scanner/scanner.go:399–483. The source supplies
rune events downstream of the caller's first rune or leading dot.
The diagnostic log uses distinct codes for each numeric diagnostic. -/
def scanNumber (initial : RuneLookahead) (dot floats : Bool) : Bool × RuneLookahead :=
  let (s,base,basePrefix,flags,invalid,seenDot) :=
    if dot then (initial,10,0,0,(0 : Int),true)
    else
      let (s,base,basePrefix,flags) :=
        if initial.cached != 48 then (initial,10,0,0)
        else
          let s := readRune initial
          match foldRune s.cached with
          | 120 => (readRune s,16,120,0)
          | 111 => (readRune s,8,111,0)
          | 98 => (readRune s,2,98,0)
          | _ => (s,8,48,1)
      let (s,invalid,more) := digits s base 0
      let seenDot := s.cached == 46 && floats
      (if seenDot then readRune s else s,base,basePrefix,flags ||| more,invalid,seenDot)
  let (s,invalid,flags) :=
    if !seenDot then (s,invalid,flags)
    else
      let s := if basePrefix == 111 || basePrefix == 98 then report s (10+prefixCode basePrefix) else s
      let (s,invalid,more) := digits s base invalid
      (s,invalid,flags ||| more)
  let s := if flags &&& 1 == 0 then report s (20+prefixCode basePrefix) else s
  let e := foldRune s.cached
  let (s,isFloat,flags) :=
    if (e == 101 || e == 112) && floats then
      let s := if e == 101 && basePrefix != 0 && basePrefix != 48 then
                 report s (if s.cached == 69 then 30 else 31)
               else if e == 112 && basePrefix != 120 then
                 report s (if s.cached == 80 then 32 else 33)
               else s
      let s := readRune s
      let s := if s.cached == 43 || s.cached == 45 then readRune s else s
      let (s,_,more) := digits s 10 0
      (if more &&& 1 == 0 then report s 34 else s,true,flags ||| more)
    else (if basePrefix == 120 && seenDot then report s 35 else s,seenDot,flags)
  let s := if !isFloat && invalid != 0 then report s (100+10*prefixCode basePrefix+invalid.toNat-48) else s
  let consumed := initial.input.length-s.input.length +
    (if s.cached == -1 && initial.cached != -1 then 1 else 0)
  let token := (if dot then [46] else []) ++ ((initial.cached::initial.input).take consumed).map Int.toNat
  let s := if flags &&& 2 != 0 && invalidSep token ≥ 0 then report s 36 else s
  (isFloat,s)

theorem scanNumber_singleDecimal :
    (scanNumber ⟨49,[],0,0,[]⟩ false true).1 = false := rfl

end GoLean.Text.Scanner
