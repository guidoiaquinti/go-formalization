import GoLean.Time.FractionComponents

namespace GoLean.Time

abbrev Octets := List Nat

def asciiText (s : String) : Octets := s.toUTF8.data.toList.map UInt8.toNat

private def hexDigit (n : Nat) : Nat := if n < 10 then 48+n else 87+n

def quoteTimeText (input : Octets) : Octets :=
  34 :: input.flatMap (fun b =>
    if b < 32 || b ≥ 128 then [92,120,hexDigit (b/16),hexDigit (b%16)]
    else if b == 34 || b == 92 then [92,b] else [b]) ++ [34]

def durationErrorText (msg value : Octets) : Octets :=
  asciiText "time: " ++ msg ++ [32] ++ quoteTimeText value

def parseErrorText (layout value layoutElem valueElem msg : Octets) : Octets :=
  asciiText "parsing time " ++ quoteTimeText value ++
    if msg.isEmpty then
      asciiText " as " ++ quoteTimeText layout ++ asciiText ": cannot parse " ++
        quoteTimeText valueElem ++ asciiText " as " ++ quoteTimeText layoutElem
    else msg

private def unit (name : Octets) : Option Nat :=
  match name with
  | [110,115] => some 1
  | [117,115] | [194,181,115] | [206,188,115] => some 1000
  | [109,115] => some 1000000
  | [115] => some 1000000000
  | [109] => some 60000000000
  | [104] => some 3600000000000
  | _ => none

private def startsNumber (b : Nat) : Bool := b == 46 || (48 ≤ b && b ≤ 57)

private def invalid : Octets := asciiText "invalid duration"

private def body : Nat → Octets → Nat → Except Octets Nat
  | _, [], total => .ok total
  | 0, _, _ => .error invalid
  | fuel+1, b :: rest, total => do
    if !startsNumber b then throw invalid
    let input := b :: rest
    let some (value, suffix) := leadingInteger input | throw invalid
    let hadInteger := suffix.length != input.length
    let (fraction, scale, suffix, hadFraction) :=
      match suffix with
      | 46 :: tail =>
        let (f,scale,remaining) := leadingFraction tail
        (f,scale,remaining,tail.length != remaining.length)
      | _ => (0,1,suffix,false)
    if !hadInteger && !hadFraction then throw invalid
    let name := suffix.takeWhile (fun ch => !startsNumber ch)
    if name.isEmpty then throw (asciiText "missing unit in duration")
    let some multiplier := unit name |
      throw (asciiText "unknown unit " ++ quoteTimeText name ++ asciiText " in duration")
    if value > 9223372036854775808 / multiplier then throw invalid
    let integral := value * multiplier
    let frac := if fraction == 0 then 0 else
      ((UInt64.ofNat fraction).toFloat * ((UInt64.ofNat multiplier).toFloat / scale)).toUInt64.toNat
    let term := integral + frac
    if term > 9223372036854775808 then throw invalid
    let total := (total + term) % 18446744073709551616
    if total > 9223372036854775808 then throw invalid
    body fuel (suffix.drop name.length) total

def parseDuration (input : Octets) : Except Octets Int := do
  let neg := input.head? == some 45
  let digits := if neg || input.head? == some 43 then input.drop 1 else input
  let decoded : Except Octets Int := do
    if digits == [48] then return 0
    if digits.isEmpty then throw invalid
    let magnitude ← body digits.length digits 0
    if neg then return -(Int.ofNat magnitude)
    else if magnitude > 9223372036854775807 then throw invalid
    else return Int.ofNat magnitude
  decoded.mapError (fun msg => durationErrorText msg input)

theorem quoteTimeText_controls :
    quoteTimeText [10,127] = [34,92,120,48,97,127,34] := rfl

theorem durationErrorText_empty :
    durationErrorText [] [] = asciiText "time:  \"\"" := rfl

theorem parseErrorText_message :
    parseErrorText [] [97] [] [] [33] = asciiText "parsing time \"a\"!" := rfl

theorem parseDuration_bareZero : parseDuration [45,48] = .ok 0 := rfl

end GoLean.Time
