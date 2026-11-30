import GoLean.Time.ParseComponents

namespace GoLean.Time

private def digit (b : Nat) : Bool := 48 ≤ b && b ≤ 57

def parseSignedOffset : List Nat → Option Nat
  | [] => none
  | sign :: rest =>
    if sign != 43 && sign != 45 then some 0
    else match leadingInteger rest with
      | none => some 0
      | some (n,left) =>
        if n > 23 || left.length == rest.length then some 0
        else some (1 + rest.length - left.length)

def parseGMT (input : List Nat) : Option Nat :=
  if input.length < 3 then none
  else if input.length == 3 then some 3
  else (parseSignedOffset (input.drop 3)).map (3+·)

def parseTimeZone (input : List Nat) : Option Nat :=
  if input.length < 3 then none
  else if input.take 4 == [67,104,83,84] || input.take 4 == [77,101,83,84] then some 4
  else if input.take 3 == [71,77,84] then parseGMT input
  else if input.head? == some 43 || input.head? == some 45 then
    (parseSignedOffset input).filter (· != 0)
  else
    let uppers := (input.take 6).takeWhile (fun b => 65 ≤ b && b ≤ 90)
    match uppers.length with
    | 3 => some 3
    | 4 => if uppers.getLast? == some 84 || uppers == [87,73,84,65] then some 4 else none
    | 5 => if uppers.getLast? == some 84 then some 5 else none
    | _ => none

def tzsetName : List Nat → Option (List Nat × List Nat)
  | 60 :: rest =>
    let name := rest.takeWhile (· != 62)
    let suffix := rest.drop name.length
    if suffix.isEmpty then none else some (name,suffix.drop 1)
  | input =>
    let name := input.takeWhile (fun b => !(digit b || b == 44 || b == 45 || b == 43))
    if name.length < 3 then none else some (name,input.drop name.length)

private def scanNumber (width : Nat) (min max : Int) :
    List Nat → Int → Bool → Option (Int × List Nat)
  | [], n, read => if read && n ≥ min then some (n,[]) else none
  | b :: rest, n, read =>
    if !digit b then
      if read && n ≥ min then some (n,b :: rest) else none
    else
      let next := (BitVec.ofInt width (10*n + Int.ofNat (b-48))).toInt
      if next > max then none else scanNumber width min max rest next true

def tzsetNum (width : Nat) (input : List Nat) (min max : Int) : Option (Int × List Nat) :=
  scanNumber width min max input 0 false

def tzsetOffset (width : Nat) (input : List Nat) : Option (Int × List Nat) := do
  let neg := input.head? == some 45
  let digits := if neg || input.head? == some 43 then input.drop 1 else input
  let (h,rest) ← tzsetNum width digits 0 168
  let signed := fun n => if neg then -n else n
  match rest with
  | 58 :: tail =>
    let (m,rest) ← tzsetNum width tail 0 59
    match rest with
    | 58 :: tail =>
      let (s,rest) ← tzsetNum width tail 0 59
      some (signed (h*3600+m*60+s),rest)
    | _ => some (signed (h*3600+m*60),rest)
  | _ => some (signed (h*3600),rest)

theorem parseSignedOffset_zero : parseSignedOffset [43,48,48] = some 3 := rfl

theorem parseGMT_short : parseGMT [71,77] = none := rfl

theorem parseTimeZone_wita : parseTimeZone [87,73,84,65] = some 4 := rfl

theorem tzsetName_emptyQuoted : tzsetName [60,62,43] = some ([],[43]) := rfl

theorem tzsetNum_suffix : tzsetNum 64 [52,50,120] 0 50 = some (42,[120]) := by decide

theorem tzsetOffset_seconds :
    tzsetOffset 64 [45,49,58,48,50,58,48,51,120] = some (-3723,[120]) := by decide

end GoLean.Time
