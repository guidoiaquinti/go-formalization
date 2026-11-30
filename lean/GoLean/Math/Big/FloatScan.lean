import GoLean.Math.Big.FloatParse

namespace GoLean.Math.Big.FloatScan

open FloatState (State)

private def asciiSpace (c : Nat) : Bool :=
  c == 32 || (c ≥ 9 && c ≤ 13)

private def isDigit (base c : Nat) : Bool :=
  (c ≥ 48 && c < 48 + min base 10) ||
  (base == 16 && ((c ≥ 65 && c ≤ 70) || (c ≥ 97 && c ≤ 102)))

private def mantissaLength (base : Nat) : List Nat → Bool → Nat
  | [], _ => 0
  | c :: rest, point =>
    if isDigit base c || c == 95 then 1 + mantissaLength base rest point
    else if c == 46 && !point then 1 + mantissaLength base rest true
    else 0

private def radixPrefix (bytes : List Nat) : Nat × Nat :=
  match bytes with
  | 48 :: c :: _ =>
    if c == 98 || c == 66 then (2,2)
    else if c == 111 || c == 79 then (8,2)
    else if c == 120 || c == 88 then (16,2)
    else (10,0)
  | _ => (10,0)

private def signLength (bytes : List Nat) : Nat :=
  if bytes.head? == some 43 || bytes.head? == some 45 then 1 else 0

private def exponentLength (bytes : List Nat) : Nat :=
  match bytes with
  | c :: rest =>
    if [69,80,101,112].contains c then
      let signed := signLength rest
      1 + signed + ((rest.drop signed).takeWhile (fun c => isDigit 10 c || c == 95)).length
    else 0
  | [] => 0

structure Observation where
  state : State
  error : String
  remaining : List Nat

-- Go 1.27.0 math/big/floatconv.go:298–302, with an ASCII fmt.Fscan state.
-- Scanner grammar consumes the numeric token without requiring EOF and
-- has no infinity branch. The bounded arithmetic comes from FloatParse.
def scan (precision mode _verb : Nat) (input : List Nat) : Observation :=
  let bytes := input.dropWhile asciiSpace
  let signed := signLength bytes
  let (base, pref) := radixPrefix (bytes.drop signed)
  let mant := signed + pref + mantissaLength base (bytes.drop (signed + pref)) false
  let head := if mant == 0 && !bytes.isEmpty then
    ⟨none, base, "number has no digits"⟩
    else FloatParse.parse (bytes.take mant) 0 precision mode
  let tail := bytes.drop mant
  let extra := if head.error.isEmpty then exponentLength tail else 0
  let result := if extra == 0 then head else FloatParse.parse (bytes.take (mant + extra)) 0 precision mode
  let initial := ⟨.zero, bytes.head? == some 45, precision, mode, 0⟩
  ⟨result.value.getD initial, result.error, tail.drop extra⟩

theorem scanVerbIgnored (p m a b : Nat) (input : List Nat) :
    scan p m a input = scan p m b input := rfl

theorem scanPrefixLeavesSpace (p m verb : Nat) :
    (scan p m verb [32,49,32,50]).remaining = [32,50] := rfl

theorem scanInfIsNotANumber (p m verb : Nat) :
    (scan p m verb [45,73,110,102]).error = "number has no digits" := rfl

end GoLean.Math.Big.FloatScan
