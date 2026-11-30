import GoLean.Time.ParseComponents

namespace GoLean.Time

private def lower (c : Nat) : Nat := if 65 ≤ c && c ≤ 90 then c+32 else c

def startsWithLowerCase (input : List Nat) : Bool :=
  input.head?.any fun b => 97 ≤ b && b ≤ 122

def matchFormatText : List Nat → List Nat → Option Bool
  | [], _ => some true
  | _ :: _, [] => none
  | a :: left, b :: right =>
    if lower a == lower b then matchFormatText left right else some false

def lookupFormatText (value : List Nat) : List (List Nat) → Nat → Int × List Nat
  | [], _ => (-1, value)
  | candidate :: rest, i =>
    if candidate.length ≤ value.length &&
        matchFormatText (value.take candidate.length) candidate == some true then
      (Int.ofNat i, value.drop candidate.length)
    else lookupFormatText value rest (i+1)

private def skipText : Nat → List Nat → List Nat → Bool × List Nat
  | 0, value, _ => (true, value)
  | _+1, value, [] => (true, value)
  | fuel+1, value, b :: rest =>
    if b == 32 then
      if !value.isEmpty && value.head? != some 32 then (false, value)
      else skipText fuel (trimLeadingSpaces value) (trimLeadingSpaces rest)
    else
      match value with
      | a :: tail => if a == b then skipText fuel tail rest else (false, value)
      | [] => (false, [])

def skipFormatText (value pattern : List Nat) : Bool × List Nat :=
  skipText pattern.length value pattern

private def months := ["January", "February", "March", "April", "May", "June",
  "July", "August", "September", "October", "November", "December"]

private def weekdays := ["Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday"]

private def unsignedDecimal (n : Int) : String := toString (BitVec.ofInt 64 n).toNat

def monthName (n : Int) : String :=
  if n ≥ 1 && n ≤ 12 then months[(n-1).toNat]!
  else "%!Month(" ++ unsignedDecimal n ++ ")"

def weekdayName (n : Int) : String :=
  if n ≥ 0 && n ≤ 6 then weekdays[n.toNat]!
  else "%!Weekday(" ++ unsignedDecimal n ++ ")"

theorem startsWithLowerCase_empty : startsWithLowerCase [] = false := rfl

theorem matchFormatText_ascii : matchFormatText [65] [97] = some true := rfl

theorem lookupFormatText_first :
    lookupFormatText [65, 66] [[97], [97, 98]] 0 = (0, [66]) := rfl

theorem skipFormatText_emptySpaces : skipFormatText [] [32, 32] = (true, []) := rfl

theorem monthName_january : monthName 1 = "January" := rfl

theorem weekdayName_sunday : weekdayName 0 = "Sunday" := rfl

end GoLean.Time
