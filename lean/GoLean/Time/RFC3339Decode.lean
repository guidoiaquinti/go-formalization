import GoLean.Time.DateContract
import GoLean.Time.FractionComponents

namespace GoLean.Time

private def readDigits (input : List Nat) (offset count min max : Nat) : Option Nat := do
  let digits := (input.drop offset).take count
  if digits.length != count || !digits.all (fun b => 48 ≤ b && b ≤ 57) then none
  else
    let n := digits.foldl (fun a b => a*10+(b-48)) 0
    if min ≤ n && n ≤ max then some n else none

private def utcWindow (_ : Int) : OffsetInterval :=
  ⟨0,-9223372036854775808,9223372036854775807⟩

private def fraction (input : List Nat) : Int × List Nat :=
  match input with
  | 46 :: rest =>
    let digits := rest.takeWhile (fun b => 48 ≤ b && b ≤ 57)
    if digits.isEmpty then (0,input) else
      let first := digits.take 9
      let nanos := first.foldl (fun a b => a*10+(b-48)) 0 * 10^(9-first.length)
      (Int.ofNat nanos,rest.drop digits.length)
  | _ => (0,input)

def parseRFC3339 (width : Nat) (input : List Nat) (localTag : Nat) (lookup : Int → Int) :
    Option (LocatedTime × Int) := do
  if input.length < 19 ||
      ![(4,45),(7,45),(10,84),(13,58),(16,58)].all
        (fun (i,b) => input[i]? == some b) then none
  else
    let y ← readDigits input 0 4 0 9999
    let m ← readDigits input 5 2 1 12
    let d ← readDigits input 8 2 1 (daysInMonth m y)
    let h ← readDigits input 11 2 0 23
    let min ← readDigits input 14 2 0 59
    let s ← readDigits input 17 2 0 59
    let (nano, suffix) := fraction (input.drop 19)
    let time ← dateTime width ⟨y,m,d,h,min,s,nano⟩ 1 utcWindow
    if suffix == [90] then some (time,0)
    else if suffix.length != 6 || suffix[3]? != some 58 then none
    else
      let sign ← suffix.head?
      if sign != 43 && sign != 45 then none else
        let hours ← readDigits suffix 1 2 0 23
        let minutes ← readDigits suffix 4 2 0 59
        let magnitude := Int.ofNat ((hours*60+minutes)*60)
        let offset := if sign == 45 then -magnitude else magnitude
        let shifted : ClockWords := {time.words with ext := time.words.ext - BitVec.ofInt 64 offset}
        let loc := if lookup (clockUnixSec shifted) == offset then localTag else 3
        some (clockSetLoc ⟨shifted,0⟩ loc,offset)

theorem parseRFC3339_short (w loc : Nat) (lookup : Int → Int) :
    parseRFC3339 w [] loc lookup = none := rfl

theorem parseRFC3339_utc :
    ((parseRFC3339 64 [49,57,55,48,45,48,49,45,48,49,84,48,48,58,48,48,58,48,48,90]
      2 (fun _ => 3600)).map fun r => r.1.words.ext.toNat) = some 62135596800 :=
  by decide

end GoLean.Time
