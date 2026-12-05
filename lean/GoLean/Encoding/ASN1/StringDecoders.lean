import GoLean.Encoding.ASN1.StringEncoders
import GoLean.Strings.IndexRune
import GoLean.Unicode.Utf8.Valid

namespace GoLean.Encoding.ASN1

/-- Go 1.27.0 asn1.go:383–391. -/
def parseNumericString := makeNumericString

/-- Go 1.27.0 asn1.go:402–411. Decoding accepts both compatibility bytes. -/
def parsePrintableString (bytes : List Nat) : Except String (List Nat) :=
  if bytes.all (fun b => isPrintable b true true) then .ok bytes
  else .error "PrintableString contains invalid character"

/-- Go 1.27.0 asn1.go:452–460. -/
def parseIA5String := makeIA5String

/-- Go 1.27.0 asn1.go:467–484. Maps every byte as Latin-1. -/
def parseT61String (bytes : List Nat) : List Nat :=
  bytes.flatMap GoLean.Strings.encodeRune

/-- Go 1.27.0 asn1.go:489–494. -/
def parseUTF8String (wordWidth : Nat) (bytes : List Nat) : Except String (List Nat) :=
  if GoLean.Unicode.Utf8.valid wordWidth bytes then .ok bytes
  else .error "asn1: invalid UTF-8 string"

private def bmpPoints : List Nat → List Nat
  | hi :: lo :: tail => (hi*256+lo) :: bmpPoints tail
  | _ => []

private def bmpAllowed (point : Nat) : Bool :=
  point != 65534 && point != 65535 &&
    !(64976 ≤ point && point ≤ 65007) && !(55296 ≤ point && point ≤ 57343)

/-- Go 1.27.0 asn1.go:500–534. A single terminal zero code unit is removed
before the remaining big-endian UCS-2 code units are encoded as UTF-8. -/
def parseBMPString (bytes : List Nat) : Except String (List Nat) :=
  if bytes.length%2 != 0 then .error "invalid BMPString"
  else
    let points := bmpPoints bytes
    let content := if points.getLast? == some 0 then points.dropLast else points
    if content.all bmpAllowed then .ok (content.flatMap GoLean.Strings.encodeRune)
    else .error "invalid BMPString"

theorem parseNumericString_empty : parseNumericString [] = .ok [] := rfl
theorem parsePrintableString_compatibility : parsePrintableString [42,38] = .ok [42,38] := rfl
theorem parseIA5String_ASCII : parseIA5String [0,127] = .ok [0,127] := rfl
theorem parseT61String_latin1 : parseT61String [65,233] = [65,195,169] := rfl
theorem parseUTF8String_empty (wordWidth : Nat) : parseUTF8String wordWidth [] = .ok [] := rfl
theorem parseBMPString_oneTerminator :
    parseBMPString [0,65,0,0,0,0] = .ok [65,0] := rfl

end GoLean.Encoding.ASN1
