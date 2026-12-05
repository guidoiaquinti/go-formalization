namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 asn1.go:427–446. The two compatibility exceptions
depend on the requested flags. -/
def isPrintable (b : Nat) (asterisk ampersand : Bool) : Bool :=
  (97 ≤ b && b ≤ 122) || (65 ≤ b && b ≤ 90) || (48 ≤ b && b ≤ 57) ||
  (39 ≤ b && b ≤ 41) || (43 ≤ b && b ≤ 47) || b == 32 || b == 58 ||
  b == 61 || b == 63 || (asterisk && b == 42) || (ampersand && b == 38)

private def validatedString (bytes : List Nat) (valid : Nat → Bool)
    (message : String) : Except String (List Nat) :=
  if bytes.all valid then .ok bytes else .error message

/-- Go 1.27.0 marshal.go:311–325. -/
def makePrintableString (bytes : List Nat) : Except String (List Nat) :=
  validatedString bytes (fun b => isPrintable b true false)
    "PrintableString contains invalid character"

/-- Go 1.27.0 marshal.go:327–335. -/
def makeIA5String (bytes : List Nat) : Except String (List Nat) :=
  validatedString bytes (fun b => b ≤ 127) "IA5String contains invalid character"

/-- Go 1.27.0 asn1.go:393–396. -/
def isNumeric (b : Nat) : Bool := (48 ≤ b && b ≤ 57) || b == 32

theorem isNumeric_space : isNumeric 32 = true := rfl

/-- Go 1.27.0 marshal.go:337–345. -/
def makeNumericString (bytes : List Nat) : Except String (List Nat) :=
  validatedString bytes isNumeric
    "NumericString contains invalid character"

/-- Go 1.27.0 marshal.go:347–349. The source string encoder copies the bytes. -/
def makeUTF8String (bytes : List Nat) : List Nat := bytes

theorem isPrintable_asterisk (asterisk ampersand : Bool) :
    isPrintable 42 asterisk ampersand = asterisk := by cases asterisk <;> cases ampersand <;> rfl
theorem makePrintableString_override :
    makePrintableString [42] = .ok [42] ∧
      makePrintableString [38] = .error "PrintableString contains invalid character" := ⟨rfl,rfl⟩
theorem makeIA5String_boundary :
    makeIA5String [127] = .ok [127] ∧
      makeIA5String [128] = .error "IA5String contains invalid character" := ⟨rfl,rfl⟩
theorem makeNumericString_spaceDigit :
    makeNumericString [32,48,57] = .ok [32,48,57] := rfl
theorem makeUTF8String_length (bytes : List Nat) :
    (makeUTF8String bytes).length = bytes.length := rfl

end GoLean.Encoding.ASN1
