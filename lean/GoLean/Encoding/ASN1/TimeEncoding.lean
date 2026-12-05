namespace GoLean.Encoding.ASN1

structure LocalTime where
  year : Int
  month : Nat
  day : Nat
  hour : Nat
  minute : Nat
  second : Nat
  zoneSeconds : Int

private def decimal (width n : Nat) : String :=
  String.ofList (((List.range width).reverse).map fun i => Char.ofNat (48+n/10^i%10))

/-- Go 1.27.0 marshal.go:351–353, for nonnegative decimal input. -/
def appendTwoDigits (dst : String) (n : Nat) : String := dst ++ decimal 2 n

/-- Go 1.27.0 marshal.go:355–361, for nonnegative decimal input. -/
def appendFourDigits (dst : String) (n : Nat) : String := dst ++ decimal 4 n

/-- Go 1.27.0 marshal.go:363–366. The year is from the local calendar fields. -/
def outsideUTCRange (t : LocalTime) : Bool := t.year < 1950 || t.year ≥ 2050

/-- Go 1.27.0 marshal.go:416–447. Offsets are truncated toward zero to minutes. -/
def appendTimeCommon (dst : String) (t : LocalTime) : String :=
  let clock := [t.month,t.day,t.hour,t.minute,t.second].foldl appendTwoDigits dst
  let offset := t.zoneSeconds.tdiv 60
  if offset = 0 then clock ++ "Z"
  else
    let sign := if offset < 0 then "-" else "+"
    appendTwoDigits (appendTwoDigits (clock ++ sign) (offset.natAbs/60)) (offset.natAbs%60)

/-- Go 1.27.0 marshal.go:390–403. -/
def appendUTCTime (dst : String) (t : LocalTime) : Except String String :=
  if outsideUTCRange t then .error "cannot represent time as UTCTime"
  else .ok (appendTimeCommon (appendTwoDigits dst (t.year.toNat%100)) t)

/-- Go 1.27.0 marshal.go:405–414. -/
def appendGeneralizedTime (dst : String) (t : LocalTime) : Except String String :=
  if t.year < 0 || t.year > 9999 then .error "cannot represent time as GeneralizedTime"
  else .ok (appendTimeCommon (appendFourDigits dst t.year.toNat) t)

theorem appendTwoDigits_zero : appendTwoDigits "" 0 = "00" := rfl
theorem appendFourDigits_two : appendFourDigits "" 2 = "0002" := rfl
theorem outsideUTCRange_1950 (t : LocalTime) :
    outsideUTCRange {t with year := 1950} = false := rfl
theorem appendTimeCommon_smallOffset :
    appendTimeCommon "" ⟨1999,12,31,23,59,58,-59⟩ = "1231235958Z" := rfl
theorem appendUTCTime_2050 (dst : String) (t : LocalTime) :
    appendUTCTime dst {t with year := 2050} = .error "cannot represent time as UTCTime" := rfl
theorem appendGeneralizedTime_0000 :
    appendGeneralizedTime "" ⟨0,1,1,0,0,0,0⟩ = .ok "00000101000000Z" := rfl

end GoLean.Encoding.ASN1
