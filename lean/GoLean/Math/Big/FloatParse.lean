import GoLean.Math.Big.FloatQuotient

namespace GoLean.Math.Big.FloatParse

open FloatState (State setInf)

private structure Digits where
  magnitude : Nat := 0
  count : Nat := 0
  fractional : Nat := 0
  dot : Bool := false
  previous : Nat := 0
  bad : Bool := false

private def digit (c : Nat) : Nat :=
  if c ≥ 48 && c ≤ 57 then c-48
  else if c ≥ 97 && c ≤ 102 then c-97+10
  else if c ≥ 65 && c ≤ 70 then c-65+10
  else 16

private def readDigits (base : Nat) (allowPoint allowSeparator : Bool) :
    List Nat → Digits → Digits × List Nat
  | [], state => (state, [])
  | c :: rest, state =>
    let d := digit c
    if d < base then
      readDigits base allowPoint allowSeparator rest
        { state with
          magnitude := state.magnitude * base + d
          count := state.count + 1
          fractional := state.fractional + (if state.dot then 1 else 0)
          previous := 1 }
    else if c == 95 && allowSeparator then
      readDigits base allowPoint allowSeparator rest
        { state with previous := 2, bad := state.bad || state.previous != 1 }
    else if c == 46 && allowPoint && !state.dot then
      readDigits base allowPoint allowSeparator rest
        { state with dot := true, previous := 0, bad := state.bad || state.previous == 2 }
    else (state, c :: rest)

private def digitsError (d : Digits) : String :=
  if d.count == 0 then "number has no digits"
  else if d.bad || d.previous == 2 then "'_' must separate successive digits"
  else ""

private def sign : List Nat → Bool × List Nat
  | 43 :: rest => (false, rest)
  | 45 :: rest => (true, rest)
  | bytes => (false, bytes)

private def selectBase (base : Nat) (bytes : List Nat) : Nat × List Nat × Nat :=
  if base != 0 then (base, bytes, 0)
  else match bytes with
    | 48 :: c :: rest =>
      if c == 98 || c == 66 then (2, rest, 1)
      else if c == 111 || c == 79 then (8, rest, 1)
      else if c == 120 || c == 88 then (16, rest, 1)
      else (10, bytes, 0)
    | _ => (10, bytes, 0)

private def exponent (bytes : List Nat) (separators : Bool) : Int × Nat × String × List Nat :=
  match bytes with
  | marker :: suffix =>
    if marker == 101 || marker == 69 || marker == 112 || marker == 80 then
      let b := if marker == 112 || marker == 80 then 2 else 10
      let (negative, rest) := sign suffix
      let (d, left) := readDigits 10 false separators rest {}
      let value := Int.ofNat d.magnitude
      (if negative then -value else value, b, digitsError d, left)
    else (0, 10, "", bytes)
  | [] => (0, 10, "", [])

structure Outcome where
  value : Option State
  base : Nat
  error : String

private def quotedByte (c : Nat) : String :=
  let hex := fun n : Nat => Char.ofNat (if n < 10 then 48+n else 87+n)
  let body := if c == 7 then "\\a" else if c == 8 then "\\b"
    else if c == 9 then "\\t" else if c == 10 then "\\n"
    else if c == 11 then "\\v" else if c == 12 then "\\f"
    else if c == 13 then "\\r" else if c == 39 then "\\'"
    else if c == 92 then "\\\\"
    else if c < 32 || c == 127 then "\\x" ++ String.ofList [hex (c/16),hex (c%16)]
    else String.singleton (Char.ofNat c)
  "'" ++ body ++ "'"

private def convert (prec mode : Nat) (negative : Bool) (mant : Digits)
    (base bin : Nat) (exp : Int) : State :=
  let p := if prec == 0 then 64 else prec
  if mant.magnitude == 0 then ⟨.zero, negative, p, mode, 0⟩
  else
    let n := Int.ofNat (mant.magnitude * bin ^ exp.toNat)
    let d := base ^ mant.fractional * bin ^ (-exp).toNat
    FloatQuotient.setRat ⟨.zero, false, p, mode, 0⟩ (if negative then -n else n) d

-- Go 1.27.0 math/big/floatconv.go:33–130, 259–282, along with
-- nat.scan's fractional grammar and ratconv.go:226–295. Small exponent
-- powers of five are exact at Go's internal working precision.
def parse (bytes : List Nat) (base prec mode : Nat) : Outcome :=
  let (negative, unsigned) := sign bytes
  if unsigned == [73,110,102] || unsigned == [105,110,102] then
    ⟨some (setInf ⟨.zero, false, prec, mode, 0⟩ negative),0,""⟩
  else if bytes.isEmpty then ⟨none,0,"EOF"⟩
  else
    let (actual, rest, previous) := selectBase base unsigned
    let (mant, left) := readDigits actual true (base == 0) rest { previous := previous }
    let err := digitsError mant
    if err != "" then ⟨none,actual,err⟩
    else
      let (exp, ebase, error, ending) := exponent left (base == 0)
      if error != "" then ⟨none,actual,error⟩
      else
        let result := convert prec mode negative mant actual ebase exp
        let extra := ending.head?.map (fun c => "expected end of string, found " ++ quotedByte c)
        ⟨some result,actual,extra.getD ""⟩


structure ScanReceipt where
  result : Outcome
  remaining : List Nat

/-- Finite byte-scanner entry point. The caller's buffer retains the first
    byte outside the mantissa and exponent. -/
def scan (bytes : List Nat) (base prec mode : Nat) : ScanReceipt :=
  if bytes.isEmpty then ⟨⟨none, 0, "EOF"⟩, []⟩
  else
    let (negative, unsigned) := sign bytes
    let (actual, rest, previous) := selectBase base unsigned
    let (mant, left) := readDigits actual true (base == 0) rest { previous := previous }
    let failure := digitsError mant
    if failure != "" then ⟨⟨none, actual, failure⟩, left⟩
    else
      let (exp, ebase, error, ending) := exponent left (base == 0)
      if error != "" then ⟨⟨none, actual, error⟩, ending⟩
      else
        let perDigit := if actual == 8 then 3 else if actual == 16 then 4 else 1
        let binaryExponent := Int.ofNat (mant.magnitude.log2 + 1) -
          Int.ofNat (mant.fractional * perDigit) + exp
        if mant.magnitude != 0 && (binaryExponent < -2147483648 || binaryExponent > 2147483647) then
          ⟨⟨none, actual, "exponent overflow"⟩, ending⟩
        else ⟨⟨some (convert prec mode negative mant actual ebase exp), actual, ""⟩, ending⟩

theorem scan_empty (base prec mode : Nat) :
    (scan [] base prec mode).result.error = "EOF" := rfl

theorem scan_preservesSuffix : (scan [49, 50, 33] 10 53 0).remaining = [33] := by decide

structure FiniteComponents where
  negative : Bool
  magnitude : Nat
  base : Nat
  fractional : Nat
  exponent : Int
  exponentBase : Nat

/-- The finite lexical result without allocating powers for the exponent. -/
def scannedFiniteComponents (bytes : List Nat) : Option FiniteComponents :=
  let (negative, unsigned) := sign bytes
  let (base, rest, previous) := selectBase 0 unsigned
  let (mant, left) := readDigits base true true rest { previous := previous }
  let (exp, exponentBase, error, ending) := exponent left true
  if digitsError mant != "" || error != "" || !ending.isEmpty then none
  else some ⟨negative, mant.magnitude, base, mant.fractional, exp, exponentBase⟩

/-- Exact terms for the finite mantissa/exponent spelling accepted by Float.SetString.
    Rat.SetString uses the same mantissa and exponent scans (math/big/ratconv.go:99–156).
    This projection is for literals whose fractional digit counts and exponents
    stay within the Rat.SetString scaling limits. -/
def scannedFiniteTerms (bytes : List Nat) : Option (Int × Nat) :=
  let (negative, unsigned) := sign bytes
  let (base, rest, previous) := selectBase 0 unsigned
  let (mant, left) := readDigits base true true rest { previous := previous }
  let (exp, exponentBase, error, ending) := exponent left true
  if digitsError mant != "" || error != "" || !ending.isEmpty then none
  else
    let magnitude := (mant.magnitude * exponentBase ^ exp.toNat)
    let denominator := base ^ mant.fractional * exponentBase ^ (-exp).toNat
    some (if negative then -(Int.ofNat magnitude) else Int.ofNat magnitude, denominator)

def parseFloat (bytes : List Nat) (base prec mode : Nat) : Outcome :=
  parse bytes base prec mode

def setString (bytes : List Nat) (prec mode : Nat) : Option State :=
  let r := parse bytes 0 prec mode
  if r.error == "" then r.value else none

theorem parseNegativeInf (prec mode : Nat) :
    (parse [45,73,110,102] 16 prec mode).base = 0 ∧
    (parse [45,73,110,102] 16 prec mode).value.isSome = true := ⟨rfl,rfl⟩

theorem parseTrailingRetainsValue (prec mode : Nat) :
    (parse [49,33] 10 prec mode).value.isSome = true ∧
    ((parse [49,33] 10 prec mode).error != "") = true := ⟨rfl,rfl⟩

theorem parseFloatEmpty (base prec mode : Nat) :
    (parseFloat [] base prec mode).error = "EOF" := rfl

theorem setStringRejectsTrailing (prec mode : Nat) :
    setString [49,33] prec mode = none := rfl

end GoLean.Math.Big.FloatParse
