import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Regexp.Syntax

private def between (x lo hi : Int) : Bool := lo ≤ x && x ≤ hi

def isalnum (rune : Int) : Bool :=
  between rune 48 57 || between rune 65 90 || between rune 97 122

def unhex (rune : Int) : Int :=
  if between rune 48 57 then rune - 48
  else if between rune 97 102 then rune - 87
  else if between rune 65 70 then rune - 55
  else -1

def isValidCaptureName (raw : List Nat) : Bool :=
  !raw.isEmpty && raw.all (fun b => b == 95 || isalnum b)

def nextRune (raw : List Nat) : Except (List Nat) (Nat × List Nat) :=
  let (rune, width) := GoLean.Unicode.Utf8.decodeRuneInString raw
  if rune == 65533 && width == 1 then .error raw
  else .ok (rune, raw.drop width)

private def scanUTF8 : Nat → List Nat → Option (List Nat)
  | 0, _ | _, [] => none
  | fuel + 1, raw =>
    match nextRune raw with
    | .error suffix => some suffix
    | .ok (_, rest) => scanUTF8 fuel rest

def checkUTF8 (raw : List Nat) : Option (List Nat) :=
  scanUTF8 raw.length raw

structure IntegerPrefix where
  value : Int := 0
  rest : List Nat := []
  ok : Bool := false

private def digit (b : Nat) : Bool := between b 48 57

private def intDigits : Int → List Nat → Int
  | n, [] => n
  | n, b :: more =>
    if n ≥ 100000000 then -1 else intDigits (10 * n + Int.ofNat b - 48) more

def parseInt (raw : List Nat) : IntegerPrefix :=
  match raw with
  | [] => {}
  | first :: tail =>
    if !digit first || (first == 48 && (tail.head?.map digit).getD false) then {}
    else
      let digits := raw.takeWhile digit
      ⟨intDigits 0 digits, raw.drop digits.length, true⟩

structure RepeatPrefix where
  low : Int := 0
  high : Int := 0
  rest : List Nat := []
  ok : Bool := false

private def closeRepeat (low high : Int) (input : List Nat) : RepeatPrefix :=
  match input with
  | 125 :: rest => ⟨low, high, rest, true⟩
  | _ => ⟨low, high, [], false⟩

def parseRepeat (raw : List Nat) : RepeatPrefix :=
  match raw with
  | 123 :: after =>
    let low := parseInt after
    if !low.ok then {} else
      match low.rest with
      | [] => { low := low.value }
      | 44 :: next =>
        match next with
        | [] => { low := low.value }
        | 125 :: rest => ⟨low.value, -1, rest, true⟩
        | _ =>
          let high := parseInt next
          if !high.ok then { low := low.value }
          else closeRepeat (if high.value < 0 then -1 else low.value) high.value high.rest
      | rest => closeRepeat low.value low.value rest
  | _ => {}

theorem isalnum_underscore : isalnum 95 = false := rfl
theorem unhex_case : unhex 70 = 15 ∧ unhex 102 = 15 := ⟨rfl, rfl⟩
theorem isValidCaptureName_digit : isValidCaptureName [49, 95] = true := rfl
theorem nextRune_empty : nextRune [] = .ok (65533, []) := rfl
theorem checkUTF8_keepsSuffix : checkUTF8 [97, 255, 98] = some [255, 98] := rfl
theorem parseInt_leadingZero : (parseInt [48, 49]).ok = false := rfl
theorem parseRepeat_openMax : (parseRepeat [123, 50, 44, 125]).high = -1 := rfl

end GoLean.Regexp.Syntax
