import GoLean.Math.Big.IntText
import GoLean.Math.Big.NatScalar

namespace GoLean.Math.Big.WordConversion

structure Divisor where
  value : Nat
  bits : Nat
  digits : Nat
deriving Repr, DecidableEq

private def tableLength (halfWords : Nat) : Nat → Nat → Nat
  | 0, _ => 1
  | fuel + 1, words =>
    if words < halfWords then 1 + tableLength halfWords fuel (2 * words) else 1

private def extend (base limit : Nat) : Nat → Nat → Nat → Nat × Nat
  | 0, value, digits => (value, digits)
  | fuel + 1, value, digits =>
    if value * base < limit then extend base limit fuel (value * base) (digits + 1)
    else (value, digits)

private def makeEntry (width base value digits : Nat) : Divisor :=
  let words := (value.log2 + width) / width
  let (value, digits) := extend base (2 ^ (words * width)) width value digits
  ⟨value, value.log2 + 1, digits⟩

private def buildTable (width base : Nat) : Nat → Divisor → List Divisor
  | 0, _ => []
  | fuel + 1, entry =>
    entry :: buildTable width base fuel (makeEntry width base (entry.value ^ 2) (2 * entry.digits))

def divisors (width base leaf words : Nat) : List Divisor :=
  if leaf == 0 || words ≤ leaf then []
  else
    let (power, digits) := NatScalar.maxPow width base
    let first := makeEntry width base (power ^ leaf) (digits * leaf)
    buildTable width base (tableLength (words / 2) 63 leaf) first

-- The recursive and iterative branches fill the same right-justified digits
-- on a sufficient buffer. The iterative branch also accepts shorter buffers.
def convertWords (value base outSize : Nat) : List Nat :=
  let digits := (IntText.utoa value (Int.ofNat base)).toOption.getD []
  List.replicate (outSize - digits.length) 48 ++ digits.drop (digits.length - outSize)

theorem divisors_disabled (width base words : Nat) :
    divisors width base 0 words = [] := rfl

theorem convertWords_lowDigits : convertWords 555 10 2 = [53,53] := rfl

end GoLean.Math.Big.WordConversion
