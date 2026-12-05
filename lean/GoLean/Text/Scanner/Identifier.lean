import GoLean.Text.Scanner.RuneLookahead
import GoLean.Unicode.Classification

namespace GoLean.Text.Scanner

/-- Go 1.27.0 text/scanner/scanner.go:346–351.
The second field records whether the custom predicate was called. -/
def isIdentRune (predicate : Option (Int → Int → Bool)) (ch index : Int) : Bool × Bool :=
  match predicate with
  | none => (ch == 95 || GoLean.Unicode.Classification.isLetter ch ||
             (index > 0 && GoLean.Unicode.Classification.isDigit ch),false)
  | some accept => if ch == -1 then (false,false) else (accept ch index,true)

private def identifierLoop (predicate : Option (Int → Int → Bool)) (s : RuneLookahead)
    (i : Int) (calls : List (Int × Int)) : Nat → RuneLookahead × List (Int × Int)
  | 0 => (s,calls.reverse)
  | fuel+1 =>
    let (accept,called) := isIdentRune predicate s.cached i
    let calls := if called then (s.cached,i)::calls else calls
    if accept then identifierLoop predicate (readRune s) (i+1) calls fuel
    else (s,calls.reverse)

/-- Go 1.27.0 text/scanner/scanner.go:353–359. The source begins after
the already accepted first rune. -/
def scanIdentifier (predicate : Option (Int → Int → Bool)) (s : RuneLookahead) :
    RuneLookahead × List (Int × Int) :=
  identifierLoop predicate (readRune s) 1 [] (s.input.length+1)

theorem isIdentRune_eof (predicate : Int → Int → Bool) (index : Int) :
    isIdentRune (some predicate) (-1) index = (false,false) := rfl

theorem scanIdentifier_empty (predicate : Int → Int → Bool) :
    (scanIdentifier (some predicate) ⟨0,[],0,0,[]⟩).2 = [] := rfl

end GoLean.Text.Scanner
