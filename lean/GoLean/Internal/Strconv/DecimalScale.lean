import GoLean.Internal.Strconv.DecimalText

namespace GoLean.Internal.Strconv.DecimalScale

open DecimalText (Decimal)

/-- Go 1.27.0 internal/strconv/decimal.go:256–266. -/
def prefixIsLessThan : List Nat → List Nat → Bool
  | _, [] => false
  | [], _ :: _ => true
  | b :: bs, c :: cs => if b == c then prefixIsLessThan bs cs else b < c

private def visible (d : Decimal) : List Nat := d.digits.take d.count
private def coefficient (d : Decimal) : Nat := (visible d).foldl (fun n b => n * 10 + b - 48) 0
private def digitBytes (n : Nat) : List Nat := (toString n).toUTF8.data.toList.map UInt8.toNat

private def fromScaled (d : Decimal) (n : Nat) (adjustment : Int) : Decimal :=
  let written := digitBytes n
  let buffered := written.take 800
  let significant := (buffered.reverse.dropWhile (· == 48)).reverse
  let point := if significant.isEmpty then 0 else
    d.point + Int.ofNat written.length - Int.ofNat d.count + adjustment
  { d with
    digits := significant
    count := significant.length
    point := point
    truncated := d.truncated || (written.drop 800).any (· != 48) }

/-- Go 1.27.0 internal/strconv/decimal.go:269–312.
The projected visible result is obtained by base-ten multiplication.
The model does not specify the bytes beyond the returned digit count. -/
def leftShift (d : Decimal) (n : Nat) : Decimal := fromScaled d (coefficient d * 2^n) 0

/-- Go 1.27.0 internal/strconv/decimal.go:110–156.
Uses the terminating decimal identity n / 2^k = n * 5^k / 10^k. -/
def rightShift (d : Decimal) (n : Nat) : Decimal :=
  if d.count == 0 then d else fromScaled d (coefficient d * 5^n) (-Int.ofNat n)

private def chunks (maxShift : Nat) (f : Decimal → Nat → Decimal) :
    Nat → Nat → Decimal → Decimal
  | 0, _, d => d
  | fuel + 1, n, d =>
    if n ≤ maxShift then f d n else chunks maxShift f fuel (n - maxShift) (f d maxShift)

/-- Go 1.27.0 internal/strconv/decimal.go:315–331. -/
def shift (d : Decimal) (size : Nat) (k : Int) : Decimal :=
  if d.count == 0 || k == 0 then d
  else
    let maxShift := size - 4
    let n := k.natAbs
    chunks maxShift (if k < 0 then rightShift else leftShift) (n / maxShift + 1) n d

private def removeSign (input : List Nat) : Bool × List Nat :=
  match input with
  | 43 :: rest => (false, rest)
  | 45 :: rest => (true, rest)
  | _ => (false, input)

private def digit (b : Nat) : Bool := 48 ≤ b && b ≤ 57

private def setMantissa (d : Decimal) (pointSeen digitSeen : Bool) :
    List Nat → Decimal × Bool × Bool × List Nat
  | [] => (d, pointSeen, digitSeen, [])
  | b :: bs =>
    if b == 95 then setMantissa d pointSeen digitSeen bs
    else if b == 46 && !pointSeen then
      setMantissa { d with point := Int.ofNat d.count } true digitSeen bs
    else if digit b then
      let next :=
        if b == 48 && d.count == 0 then { d with point := d.point - 1 }
        else if d.count < 800 then
          { d with digits := visible d ++ [b], count := d.count + 1 }
        else { d with truncated := d.truncated || b != 48 }
      setMantissa next pointSeen true bs
    else (d, pointSeen, digitSeen, b :: bs)

private def exponent (value : Nat) : List Nat → Nat × List Nat
  | [] => (value, [])
  | b :: bs =>
    if b == 95 then exponent value bs
    else if digit b then exponent (if value < 10000 then 10 * value + b - 48 else value) bs
    else (value, b :: bs)

/-- Go 1.27.0 internal/strconv/atof.go:80–175.
Compares the exact partially populated decimal as well as the success flag.
The source delegates underscore validation to the prior lexical scan. -/
def set (d : Decimal) (input : List Nat) : Decimal × Bool :=
  let (negative, body) := removeSign input
  let (d, pointSeen, digitSeen, rest) :=
    setMantissa { d with negative, truncated := false } false false body
  if !digitSeen || pointSeen && rest.head? == some 46 then (d, false)
  else
    let d := if pointSeen then d else { d with point := Int.ofNat d.count }
    match rest with
    | [] => (d, true)
    | b :: after =>
      if b == 69 || b == 101 then
        let (negativeExponent, raw) := removeSign after
        if !raw.head?.any digit then (d, false)
        else
          let (n, tail) := exponent 0 raw
          let e := if negativeExponent then -Int.ofNat n else Int.ofNat n
          ({ d with point := d.point + e }, tail.isEmpty)
      else (d, false)

theorem prefixIsLessThan_emptySuffix (input : List Nat) :
    prefixIsLessThan input [] = false := by cases input <;> rfl

theorem leftShift_one : (leftShift ⟨[49], 1, 1, false, false⟩ 1).digits = [50] := by decide

theorem rightShift_zero (d : Decimal) (h : d.count = 0) : rightShift d 60 = d := by
  simp [rightShift, h]

theorem shift_zero (d : Decimal) (size : Nat) : shift d size 0 = d := by
  simp [shift]

theorem set_empty (d : Decimal) : set d [] = ({ d with negative := false, truncated := false }, false) :=
  rfl

end GoLean.Internal.Strconv.DecimalScale
