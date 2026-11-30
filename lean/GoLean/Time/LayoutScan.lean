import GoLean.Time.FormatText
import GoLean.Time.FractionComponents

namespace GoLean.Time

private def textBytes (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat

private structure LayoutToken where
  pattern : List Nat
  code : Nat
  keep : Nat := 0
  guardsLowerCase : Bool := false

private def token (s : String) (code : Nat) (keep := 0) (guard := false) : LayoutToken :=
  ⟨textBytes s, code, keep, guard⟩

private def tokens : List LayoutToken :=
  [token "January" 257, token "Jan" 258 0 true,
   token "Monday" 261, token "Mon" 262 0 true, token "MST" 23,
   token "01" 260, token "02" 265, token "03" 1038, token "04" 1040,
   token "05" 1042, token "06" 276, token "002" 523,
   token "15" 1036, token "1" 259, token "2006" 275, token "2" 263,
   token "_2006" 275 1, token "_2" 264, token "__2" 522,
   token "3" 1037, token "4" 1039, token "5" 1041, token "PM" 1045, token "pm" 1046,
   token "-070000" 30, token "-07:00:00" 33, token "-0700" 29, token "-07:00" 32,
   token "-07" 31,
   token "Z070000" 25, token "Z07:00:00" 28, token "Z0700" 24, token "Z07:00" 27,
   token "Z07" 26]

private def staticToken (input : List Nat) : Option (Nat × Nat × List Nat) := do
  let found ← tokens.find? fun t =>
    input.take t.pattern.length == t.pattern &&
      (!t.guardsLowerCase || !startsWithLowerCase (input.drop t.pattern.length))
  return (found.code, found.keep, input.drop found.pattern.length)

private def fractionalToken : List Nat → Option (Nat × Nat × List Nat)
  | sep :: digit :: rest =>
    if delimiterByte sep && (digit == 48 || digit == 57) then
      let extra := rest.takeWhile (· == digit)
      let suffix := rest.drop extra.length
      if numeralAt suffix 0 == some true then none
      else
        let code : BitVec 32 := if digit == 48 then 34 else 35
        let count := BitVec.ofNat 32 (extra.length + 1)
        some ((packFractionFormat code count (Int.ofNat sep)).toNat, 0, suffix)
    else none
  | _ => none

private def scan (rev : List Nat) : List Nat → List Nat × Nat × List Nat
  | [] => (rev.reverse, 0, [])
  | lead :: rest =>
    let input := lead :: rest
    match (fractionalToken input).orElse (fun _ => staticToken input) with
    | some (code, keep, suffix) => (rev.reverse ++ input.take keep, code, suffix)
    | none => scan (lead :: rev) rest

def nextStdChunk (layout : List Nat) : List Nat × Nat × List Nat :=
  scan [] layout

theorem nextStdChunk_underscoreYear :
    nextStdChunk [95,50,48,48,54,120] = ([95],275,[120]) := by decide

theorem nextStdChunk_rejectAbbreviatedWord :
    nextStdChunk [74,97,110,120] = ([74,97,110,120],0,[]) := by decide

end GoLean.Time
