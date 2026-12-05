import GoLean.Encoding.ASN1.TimeEncoding
import GoLean.Time.DateComponents
import GoLean.Time.ParseComponents

namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 marshal.go:368–377. The byte encoder contains the appended timestamp. -/
def makeUTCTime (value : LocalTime) : Except String String := appendUTCTime "" value

/-- Go 1.27.0 marshal.go:379–388. -/
def makeGeneralizedTime (value : LocalTime) : Except String String := appendGeneralizedTime "" value

private def number2 (bytes : List Nat) := GoLean.Time.takeNumber2 bytes true

private def zone : List Nat → Option Int
  | [90] => some 0
  | [sign,a,b,c,d] => do
    if sign != 43 && sign != 45 then none else
    let (h,rest) ← number2 [a,b,c,d]
    let (m,_) ← number2 rest
    if h ≥ 24 || m ≥ 60 || h+m = 0 then none
    else
      let abs : Int := Int.ofNat (h*3600+m*60)
      some (if sign = 45 then -abs else abs)
  | _ => none

private def fraction (bytes : List Nat) : Option (Nat × List Nat) :=
  match bytes with
  | 46 :: rest =>
    let ds := rest.takeWhile (fun b => 48 ≤ b && b ≤ 57)
    if ds.isEmpty || ds.length > 9 || ds.getLast? = some 48 then none
    else
      let decimal := ds.foldl (fun value b => value*10+(b-48)) 0
      some (decimal*10^(9-ds.length), rest.drop ds.length)
  | _ => some (0,bytes)

private def fixedDate (year : Nat) (bytes : List Nat) :
    Option (Nat × Nat × Nat × Nat × List Nat) := do
  let (month,rest) ← number2 bytes
  let (day,rest) ← number2 rest
  let (hour,rest) ← number2 rest
  let (minute,rest) ← number2 rest
  if month = 0 || month > 12 || day = 0 || day > GoLean.Time.daysInMonth month year ||
      hour ≥ 24 || minute ≥ 60 then none
  else some (month,day,hour,minute,rest)

/-- Go 1.27.0 asn1.go:336–361. Models normalized canonical fields rather
than timezone names or time.Time's internal Unix timestamp representation. -/
def parseUTCTime (bytes : List Nat) : Option (LocalTime × Nat) := do
  let (yy,rest) ← number2 bytes
  let year := if yy ≥ 50 then 1900+yy else 2000+yy
  let (month,day,hour,minute,rest) ← fixedDate year rest
  let (second,rest) := (number2 rest).getD (0,rest)
  if second ≥ 60 then none else
    let offset ← zone rest
    some (⟨year,month,day,hour,minute,second,offset⟩,0)

/-- Go 1.27.0 asn1.go:364–376, on canonical timestamp strings. -/
def parseGeneralizedTime (bytes : List Nat) : Option (LocalTime × Nat) := do
  let (high,rest) ← number2 bytes
  let (low,rest) ← number2 rest
  let year := 100*high+low
  let (month,day,hour,minute,rest) ← fixedDate year rest
  let (second,rest) ← number2 rest
  let (nanosecond,rest) ← fraction rest
  if second ≥ 60 then none else
    let offset ← zone rest
    some (⟨year,month,day,hour,minute,second,offset⟩,nanosecond)

theorem makeUTCTime_append (value : LocalTime) :
    makeUTCTime value = appendUTCTime "" value := rfl
theorem makeGeneralizedTime_append (value : LocalTime) :
    makeGeneralizedTime value = appendGeneralizedTime "" value := rfl

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

theorem parseUTCTime_pivot :
    (parseUTCTime (ascii "500101000000Z")).map (fun t => t.1.year) = some 1950 := rfl
theorem parseGeneralizedTime_fraction :
    (parseGeneralizedTime (ascii "20000229000000.125Z")).map Prod.snd = some 125000000 := rfl

end GoLean.Encoding.ASN1
