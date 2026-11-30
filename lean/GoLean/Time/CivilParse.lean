import GoLean.Time.DateContract
import GoLean.Time.ParseComponents

namespace GoLean.Time

abbrev CivilParseBytes := List Nat

inductive CivilLayout
  | date | clock | dateClock | meridiem | namedZone | numericZone
  deriving BEq

private def ascii (s : String) : CivilParseBytes := s.toUTF8.data.toList.map UInt8.toNat

private def eat (value : CivilParseBytes) (b : Nat) : Option CivilParseBytes :=
  match value with
  | a :: rest => if a == b then some rest else none
  | _ => none

private def digit (b : Nat) : Bool := 48 ≤ b && b ≤ 57

private def decimal (bs : CivilParseBytes) : Nat :=
  bs.foldl (fun n b => 10 * n + b - 48) 0

private def yearField (value : CivilParseBytes) : Option (Nat × CivilParseBytes) := do
  let ds := value.take 4
  if ds.length != 4 || !ds.all digit then none else some (decimal ds, value.drop 4)

private def ymd (value : CivilParseBytes) : Option (Nat × Nat × Nat × CivilParseBytes) := do
  let (y, s) ← yearField value
  let (m, s) ← takeNumber2 (← eat s 45) true
  let (d, s) ← takeNumber2 (← eat s 45) true
  if m < 1 || m > 12 || d < 1 || d > daysInMonth m y then none else some (y,m,d,s)

private def optionalFraction (s : CivilParseBytes) : Nat × CivilParseBytes :=
  match s with
  | b :: tail =>
    let ds := tail.takeWhile digit
    if !delimiterByte b || ds.isEmpty then (0,s)
    else
      let first := ds.take 9
      (decimal first * 10^(9-first.length), tail.drop ds.length)
  | _ => (0,s)

private def clockParts (s : CivilParseBytes) : Option (Nat × Nat × Nat × Nat × CivilParseBytes) := do
  let (h,s) ← takeNumber2 s true
  let (m,s) ← takeNumber2 (← eat s 58) true
  let (sec,s) ← takeNumber2 (← eat s 58) true
  if h ≥ 24 || m ≥ 60 || sec ≥ 60 then none else
    let (ns,s) := optionalFraction s
    some (h,m,sec,ns,s)

structure CivilParseLocation where
  identity : Nat
  offset : Int
  name : CivilParseBytes

structure CivilParseResult where
  wall : LocatedTime
  offset : Int

private def utcParseLocation : CivilParseLocation := ⟨1,0,ascii "UTC"⟩

private def selectedZone (layout : CivilLayout) (s : CivilParseBytes) (zone : CivilParseLocation)
    (fixedLocal : CivilParseLocation) : Option CivilParseLocation := do
  if layout == .namedZone then
    let name ← eat s 32
    if name == ascii "UTC" then some utcParseLocation
    else if name == fixedLocal.name then some fixedLocal
    else if name == ascii "ABC" then some ⟨3,0,name⟩
    else none
  else if layout == .numericZone then
    let s ← eat s 32
    let sign ← s.head?
    if sign != 43 && sign != 45 then none else
      let (h,s) ← takeNumber2 (s.drop 1) true
      let (m,s) ← takeNumber2 (← eat s 58) true
      if !s.isEmpty || h ≥ 24 || m ≥ 60 then none else
        let magnitude := Int.ofNat (3600*h+60*m)
        let offset := if sign == 45 then -magnitude else magnitude
        if offset == fixedLocal.offset then some fixedLocal else some ⟨3,offset,[]⟩
  else if s.isEmpty then some zone else none

def parseCivilLayout (width : Nat) (layout : CivilLayout) (value : CivilParseBytes)
    (defaultLocation fixedLocal : CivilParseLocation) : Option CivilParseResult := do
  let (y,m,d,s) ← if layout == .clock || layout == .meridiem then some (0,1,1,value)
    else ymd value
  let (h,min,sec,ns,s) ← if layout == .date then some (0,0,0,0,s)
    else if layout == .clock || layout == .meridiem then clockParts s
    else clockParts (← eat s 32)
  let (h,s) ← if layout != .meridiem then some (h,s)
    else do
      let marker ← eat s 32
      if h > 12 then none
      else if marker == ascii "AM" then some (h%12,[])
      else if marker == ascii "PM" then some (h%12+12,[])
      else none
  let zone ← selectedZone layout s defaultLocation fixedLocal
  let wall ← dateTime width ⟨y,m,d,h,min,sec,ns⟩ zone.identity
    (fun _ => ⟨zone.offset,-9223372036854775808,9223372036854775807⟩)
  some ⟨wall,zone.offset⟩

def timeParse (width : Nat) (layout : CivilLayout) (value : CivilParseBytes)
    (fixedLocal : CivilParseLocation) := parseCivilLayout width layout value utcParseLocation fixedLocal

def timeParseInLocation (width : Nat) (layout : CivilLayout) (value : CivilParseBytes)
    (fixedLocal : CivilParseLocation) := parseCivilLayout width layout value fixedLocal fixedLocal

private def epochDate := ascii "1970-01-01"
private def custom : CivilParseLocation := ⟨2,3600,ascii "TST"⟩

theorem parseCivilLayout_empty (width : Nat) (base fixedLocal : CivilParseLocation) :
    (parseCivilLayout width .date [] base fixedLocal).isNone = true := rfl

theorem timeParse_utc :
    ((timeParse 64 .date epochDate custom).map (·.wall.words.ext.toNat)) = some 62135596800 := by decide

theorem timeParseInLocation_offset :
    ((timeParseInLocation 64 .date epochDate custom).map (·.wall.words.ext.toNat)) = some 62135593200 := by decide

end GoLean.Time
