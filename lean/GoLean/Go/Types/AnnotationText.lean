import GoLean.Unicode.Utf8.DecodeRuneInString
import GoLean.Strings.IndexRune

namespace GoLean.Go.Types.AnnotationText

private def stripped : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, bytes =>
    let (rune, width) := Unicode.Utf8.decodeRuneInString bytes
    let rest := stripped fuel (bytes.drop width)
    if 0x2080 ≤ rune ∧ rune < 0x208a then rest
    else Strings.encodeRune rune ++ rest

/-- Go 1.27.0 src/go/types/format.go:173–185. Go range replaces each
    malformed byte during the scan. The original string is returned unless
    the builder produced strictly fewer bytes. -/
def stripAnnotations (bytes : List Nat) : List Nat :=
  let result := stripped bytes.length bytes
  if result.length < bytes.length then result else bytes

private def prependDigits : Nat → Nat → List Nat → List Nat
  | 0, _, bytes => bytes
  | fuel + 1, value, bytes =>
    let result := Strings.encodeRune (0x2080 + value % 10) ++ bytes
    let next := value / 10
    if next = 0 then result else prependDigits fuel next result

/-- Go 1.27.0 src/go/types/typestring.go:507–520. Prepend one subscript
    per decimal digit, including a single digit for zero. UInt64 needs
    at most twenty decimal digits. -/
def subscript (value : UInt64) : List Nat :=
  prependDigits 20 value.toNat []

theorem stripAnnotations_byteGuard :
    stripAnnotations [0xff, 0xe2, 0x82, 0x80] = [0xef, 0xbf, 0xbd] ∧
    stripAnnotations [0xff] = [0xff] ∧
    stripAnnotations [0x23, 0xe2, 0x82, 0x8a] = [0x23, 0xe2, 0x82, 0x8a] := by decide

theorem subscript_digitOrder :
    subscript 0 = [0xe2, 0x82, 0x80] ∧
    subscript 901 = [0xe2, 0x82, 0x89, 0xe2, 0x82, 0x80, 0xe2, 0x82, 0x81] := by decide

end GoLean.Go.Types.AnnotationText
