namespace GoLean.Mime.QuotedPrintable

/-- Go 1.27.0 mime/quotedprintable/reader.go:30–41.
An error carries the offending raw byte. -/
def fromHex (byte : BitVec 8) : Except Nat Nat :=
  let n := byte.toNat
  if 48 ≤ n && n ≤ 57 then .ok (n-48)
  else if 65 ≤ n && n ≤ 70 then .ok (n-65+10)
  else if 97 ≤ n && n ≤ 102 then .ok (n-97+10)
  else .error n

/-- Go 1.27.0 mime/quotedprintable/reader.go:43–55.
Error code 256 represents unexpected EOF. -/
def readHexByte : List (BitVec 8) → Except Nat Nat
  | high :: low :: _ => do
    let a ← fromHex high
    let b ← fromHex low
    return (a <<< 4) ||| b
  | _ => .error 256

def isQPDiscardWhitespace (rune : Int) : Bool :=
  rune == 10 || rune == 13 || rune == 32 || rune == 9

def isWhitespace (byte : BitVec 8) : Bool :=
  byte == 32 || byte == 9

theorem fromHex_lowercase : fromHex 97 = .ok 10 ∧ fromHex 102 = .ok 15 := ⟨rfl,rfl⟩

theorem readHexByte_short (byte : BitVec 8) :
    readHexByte [byte] = .error 256 := rfl

theorem readHexByte_first_error (high low : BitVec 8) (rest : List (BitVec 8)) (error : Nat)
    (invalid : fromHex high = .error error) :
    readHexByte (high :: low :: rest) = .error error := by
  simp [readHexByte, invalid, bind, Except.bind]

theorem isQPDiscardWhitespace_values (rune : Int) :
    isQPDiscardWhitespace rune = true ↔ rune = 10 ∨ rune = 13 ∨ rune = 32 ∨ rune = 9 := by
  simp [isQPDiscardWhitespace, or_assoc]

theorem isWhitespace_values (byte : BitVec 8) :
    isWhitespace byte = true ↔ byte = 32 ∨ byte = 9 := by
  simp [isWhitespace]

end GoLean.Mime.QuotedPrintable
