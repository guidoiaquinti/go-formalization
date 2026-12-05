import GoLean.Text.Scanner.NumericHelpers
import GoLean.Text.Scanner.RuneLookahead

namespace GoLean.Text.Scanner

/-- Go 1.27.0 text/scanner/scanner.go:372–397. The rune source supplies
the outcomes of scanner.next, including malformed UTF-8 events. -/
private def digitsLoop (s : RuneLookahead) (base invalid : Int) (flags : Nat) :
    Nat → RuneLookahead × Int × Nat
  | 0 => (s,invalid,flags)
  | fuel+1 =>
    let ch := s.cached
    let r := BitVec.ofInt 32 ch
    let sep := ch == 95
    let digit := if base ≤ 10 then isDecimal r else isHex r
    if !sep && !digit then (s,invalid,flags)
    else
      let invalid := if !sep && base ≤ 10 && invalid == 0 && ch ≥ 48+base then ch else invalid
      digitsLoop (readRune s) base invalid (flags ||| if sep then 2 else 1) fuel

def digits (s : RuneLookahead) (base invalid : Int) : RuneLookahead × Int × Nat :=
  digitsLoop s base invalid 0 (s.input.length+1)

/-- Go 1.27.0 text/scanner/scanner.go:548–557. The callback flag
records the invalid character escape error after any reader callbacks. -/
def scanDigits (s : RuneLookahead) (base : Int) : Nat → RuneLookahead × Bool
  | 0 => (s,false)
  | n+1 =>
    if digitVal (BitVec.ofInt 32 s.cached) < base then scanDigits (readRune s) base n
    else (s,true)

theorem scanDigits_zero (s : RuneLookahead) (b : Int) : scanDigits s b 0 = (s,false) := rfl

theorem digits_initialSeparator :
    (digits ⟨95,[],0,0,[]⟩ 10 0).2 = (0,2) := rfl

end GoLean.Text.Scanner
