namespace GoLean.Time

private def decimalByte (b : Nat) : Bool := 48 ≤ b && b ≤ 57

def numeralAt (s : List Nat) (i : Int) : Option Bool :=
  if i < 0 then none else (s[i.toNat]?).map decimalByte |>.orElse (fun _ => some false)

def delimiterByte (b : Nat) : Bool := b == 44 || b == 46

def trimLeadingSpaces (s : List Nat) : List Nat := s.dropWhile (· == 32)

private def decimal (s : List Nat) : Nat :=
  s.foldl (fun n b => 10*n + (b-48)) 0

private def takeNumber (width : Nat) (s : List Nat) (fixed : Bool) :
    Option (Nat × List Nat) :=
  let digits := (s.take width).takeWhile decimalByte
  if digits.isEmpty || (fixed && digits.length != width) then none
  else some (decimal digits, s.drop digits.length)

def takeNumber2 := takeNumber 2

def takeNumber3 := takeNumber 3

def leadingInteger (s : List Nat) : Option (Nat × List Nat) :=
  let digits := s.takeWhile decimalByte
  let n := decimal digits
  if n > 9223372036854775808 then none else some (n, s.drop digits.length)

def parseInteger (wordSize : Nat) (s : List Nat) : Option Int :=
  let neg := s.head? == some 45
  let signed := neg || s.head? == some 43
  match leadingInteger (if signed then s.drop 1 else s) with
  | some (n, []) =>
    some ((BitVec.ofInt wordSize (if neg then -(Int.ofNat n) else Int.ofNat n)).toInt)
  | _ => none

theorem numeralAt_negative (s : List Nat) : numeralAt s (-1) = none := by simp [numeralAt]

theorem delimiterByte_comma : delimiterByte 44 = true := rfl

theorem trimLeadingSpaces_keepsTab : trimLeadingSpaces [32, 9, 32] = [9, 32] := rfl

theorem takeNumber2_short : takeNumber2 [49, 120] true = none := rfl

theorem takeNumber3_prefix : takeNumber3 [49, 50, 51, 52] true = some (123, [52]) := rfl

theorem leadingInteger_noDigits : leadingInteger [120] = some (0, [120]) := rfl

theorem parseInteger_bareSign : parseInteger 64 [45] = some 0 := by decide

end GoLean.Time
