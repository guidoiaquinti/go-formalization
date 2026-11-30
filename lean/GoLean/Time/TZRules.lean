import GoLean.Time.ZoneLexical
import GoLean.Time.DateComponents
import GoLean.Time.CalendarConversion

namespace GoLean.Time

inductive TZKind where
  | julian
  | ordinal
  | monthWeekday

structure TZRule where
  kind : TZKind
  day : Int
  week : Nat := 0
  month : Nat := 0
  atSecond : Int := 7200

private def dot : List Nat → Option (List Nat)
  | 46 :: rest => some rest
  | _ => none

def tzsetRule (width : Nat) (input : List Nat) : Option (TZRule × List Nat) := do
  let (r, rest) ← match input with
    | 74 :: rest => do
      let (d,s) ← tzsetNum width rest 1 365
      some (TZRule.mk .julian d 0 0 7200,s)
    | 77 :: rest => do
      let (m,s) ← tzsetNum width rest 1 12
      let (w,s) ← tzsetNum width (← dot s) 1 5
      let (d,s) ← tzsetNum width (← dot s) 0 6
      some (TZRule.mk .monthWeekday d w.toNat m.toNat 7200,s)
    | _ => do
      let (d,s) ← tzsetNum width input 0 365
      some (TZRule.mk .ordinal d 0 0 7200,s)
  match rest with
  | 47 :: tail => do
    let (sec,left) ← tzsetOffset width tail
    some ({r with atSecond := sec},left)
  | _ => some (r,rest)

private def signed (w : Nat) (x : Int) : Int := (BitVec.ofInt w x).toInt

def tzruleTime (width : Nat) (year : Int) (r : TZRule) (offset : Int) : Int :=
  let day : Int := match r.kind with
    | .julian => r.day-1 + (if gregorianLeap year && r.day ≥ 60 then 1 else 0)
    | .ordinal => r.day
    | .monthWeekday =>
      let m : Int := Int.ofNat ((r.month+9)%12+1)
      let y := if r.month ≤ 2 then signed width (year-1) else year
      let a := y.tdiv 100
      let b := y.tmod 100
      let weekday := ((26*m-2).tdiv 10 + 1 + b + b.tdiv 4 + a.tdiv 4 - 2*a) % 7
      let first := (r.day-weekday) % 7
      let step := fun d _ => if d+7 ≥ Int.ofNat (daysInMonth r.month year) then d else d+7
      let date := (List.range (r.week-1)).foldl step first
      date + daysBeforeMonth r.month + (if gregorianLeap year && r.month > 2 then 1 else 0)
  signed width (day*86400 + r.atSecond-offset)

structure TZSelection where
  name : List Nat
  offset : Int
  first : Int
  stop : Int
  daylight : Bool

private def comma : List Nat → Option (List Nat)
  | 44 :: rest => some rest
  | _ => none

private def defaultBegin : TZRule := ⟨.monthWeekday,0,2,3,7200⟩
private def defaultEnd : TZRule := ⟨.monthWeekday,0,1,11,7200⟩

def tzset (w : Nat) (input : List Nat) (lastTx sec : Int) : Option TZSelection := do
  let (stdName,rest) ← tzsetName input
  let (std,rest) ← tzsetOffset w rest
  let std := -std
  if rest.isEmpty || rest.head? == some 44 then
    return ⟨stdName,std,lastTx,9223372036854775807,false⟩
  let (dstName,rest) ← tzsetName rest
  let (dst,rest) ←
    if rest.isEmpty || rest.head? == some 44 then some (std+3600,rest)
    else (tzsetOffset w rest).map fun (off,tail) => (-off,tail)
  let (begin,ending) ←
    if rest.isEmpty then some (defaultBegin,defaultEnd)
    else do
      if rest.head? != some 44 && rest.head? != some 59 then none
      else
        let (first,rest) ← tzsetRule w (rest.drop 1)
        let (last,rest) ← tzsetRule w (← comma rest)
        if rest.isEmpty then some (first,last) else none
  let abs := BitVec.ofInt 64 (sec + 9223372028741760000)
  let (year,yday) := yearDayFromAbsoluteDays w (BitVec.ofNat 64 (absoluteDays abs))
  let within := (yday-1)*86400 + sec.tmod 86400
  let startOfYear := signed 64 (sec-within)
  let a := tzruleTime w year begin std
  let b := tzruleTime w year ending dst
  let (a,b,outer,inner,outerOff,innerOff,outerDST,innerDST) :=
    if b < a then (b,a,dstName,stdName,dst,std,true,false)
    else (a,b,stdName,dstName,std,dst,false,true)
  let atYearOffset := fun n => signed 64 (startOfYear+n)
  if within < a then some ⟨outer,outerOff,startOfYear,atYearOffset a,outerDST⟩
  else if within ≥ b then some ⟨outer,outerOff,atYearOffset b,atYearOffset (365*86400),outerDST⟩
  else some ⟨inner,innerOff,atYearOffset a,atYearOffset b,innerDST⟩

theorem tzsetRule_empty (w : Nat) : tzsetRule w [] = none := rfl

theorem tzruleTime_leap :
    tzruleTime 64 2000 ⟨.julian,60,0,0,0⟩ 0 = 5184000 := by decide

theorem tzset_empty (w : Nat) (last sec : Int) : tzset w [] last sec = none := rfl

end GoLean.Time
