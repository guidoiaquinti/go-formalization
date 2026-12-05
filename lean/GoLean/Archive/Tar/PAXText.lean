namespace GoLean.Archive.Tar

private def cut (text : String) (sep : Char) : String × Option String :=
  let leading := text.toList.takeWhile (· ≠ sep)
  let suffix := text.toList.drop leading.length
  (String.ofList leading, if suffix.isEmpty then none else some (String.ofList (suffix.drop 1)))

private def decimal (digits : List Char) : Option Nat := do
  if digits.isEmpty || !digits.all Char.isDigit then none
  else some (digits.foldl (fun n c => 10 * n + c.toNat - '0'.toNat) 0)

private def signedDecimal (text : String) : Option Int := do
  let value ← match text.toList with
    | '-' :: digits => (decimal digits).map (fun n => -Int.ofNat n)
    | '+' :: digits => (decimal digits).map Int.ofNat
    | digits => (decimal digits).map Int.ofNat
  if value < -9223372036854775808 || value > 9223372036854775807 then none else some value

/-- Go 1.27.0, archive/tar/strconv.go:200–231. Normalized seconds and
nanoseconds, with values around Unix-normalization overflow outside scope. -/
def parsePAXTime (text : String) : Option (Int × Int) := do
  let (whole, fraction) := cut text '.'
  let seconds ← signedDecimal whole
  let digits := (fraction.getD "").toList
  if !digits.all Char.isDigit then none else
    let nine := digits.take 9 ++ List.replicate (9 - digits.length) '0'
    let nanos ← decimal nine
    let offset : Int := if whole.startsWith "-" then -Int.ofNat nanos else Int.ofNat nanos
    some (seconds + offset / 1000000000, offset % 1000000000)

/-- Go 1.27.0, archive/tar/strconv.go:235–249. Input is a normalized
Unix pair with 0 ≤ nanos < 10^9. -/
def formatPAXTime (secs : Int) (nanos : Nat) : String :=
  if nanos == 0 then toString secs else
    let (sign, whole, frac) :=
      if secs < 0 then ("-", -(secs + 1), 1000000000 - nanos) else ("", secs, nanos)
    let digits := (toString frac).toList
    let padded := List.replicate (9 - digits.length) '0' ++ digits
    let trimmed := String.ofList ((padded.reverse.dropWhile (· == '0')).reverse)
    s!"{sign}{whole}.{trimmed}"

/-- Go 1.27.0, archive/tar/strconv.go:319–329. -/
def validPAXRecord (key value : String) : Bool :=
  if key.isEmpty || key.contains '=' then false
  else if ["path", "linkpath", "uname", "gname"].contains key then !value.contains (Char.ofNat 0)
  else !key.contains (Char.ofNat 0)

/-- Go 1.27.0, archive/tar/strconv.go:291–307. -/
def formatPAXRecord (key value : String) : Option String :=
  if !validPAXRecord key value then none else
    let base := key.utf8ByteSize + value.utf8ByteSize + 3
    let estimate := base + (toString base).utf8ByteSize
    let size := base + (toString estimate).utf8ByteSize
    some s!"{size} {key}={value}\n"

/-- Go 1.27.0, archive/tar/strconv.go:254–288. ASCII text only, so byte and
character offsets agree. Failure returns none; Go's error remainder is the input. -/
def parsePAXRecord (text : String) : Option (String × String × String) := do
  let (token, suffix) := cut text ' '
  let suffix ← suffix
  let size ← signedDecimal token
  if size < 5 || size > text.utf8ByteSize then none else
    let n := size.toNat - (token.utf8ByteSize + 1)
    if n == 0 || suffix.toList[n - 1]? != some '\n' then none else
      let record := String.ofList (suffix.toList.take (n - 1))
      let (key, value) := cut record '='
      let value ← value
      if !validPAXRecord key value then none else
        some (key, value, String.ofList (suffix.toList.drop n))

theorem parsePAXTime_empty : parsePAXTime "" = none := rfl
theorem formatPAXTime_negative_zero : formatPAXTime (-1) 500000000 = "-0.5" := by decide
theorem parsePAXRecord_empty : parsePAXRecord "" = none := rfl
theorem formatPAXRecord_empty_key (v : String) : formatPAXRecord "" v = none := rfl
theorem validPAXRecord_empty_key (v : String) : validPAXRecord "" v = false := rfl

end GoLean.Archive.Tar
