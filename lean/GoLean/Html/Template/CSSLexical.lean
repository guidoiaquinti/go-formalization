import GoLean.Strconv.Unhex
import GoLean.Unicode.Utf8.AppendRune
import GoLean.Unicode.Utf8.DecodeLastRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Html.Template.CSSLexical

/-- Go 1.27.0 html/template/css.go:39–53. -/
def isCSSNmchar (r : Int) : Bool :=
  (97 ≤ r && r ≤ 122) || (65 ≤ r && r ≤ 90) || (48 ≤ r && r ≤ 57) ||
  r == 45 || r == 95 || (0x80 ≤ r && r ≤ 0xd7ff) || (0xe000 ≤ r && r ≤ 0xfffd) ||
    (0x10000 ≤ r && r ≤ 0x10ffff)

private def asciiLower (byte : Nat) : Nat :=
  if 65 ≤ byte ∧ byte ≤ 90 then byte + 32 else byte

/-- Go 1.27.0 html/template/css.go:17–34, for ASCII keywords. A suffix
that lowercases entirely to ASCII at the same byte length was already ASCII. -/
def endsWithCSSKeyword (input keyword : List Nat) : Bool :=
  if input.length < keyword.length then false
  else
    let index := input.length - keyword.length
    let preceding := (GoLean.Unicode.Utf8.decodeLastRune (input.take index)).1
    (index == 0 || !isCSSNmchar preceding) && (input.drop index).map asciiLower == keyword

/-- Go 1.27.0 html/template/css.go:104–106. -/
def isHex (c : Nat) : Bool := (GoLean.Strconv.unhex (UInt8.ofNat c)).2

/-- Go 1.27.0 html/template/css.go:109–125. None records the panic.
The accumulator is a signed Go rune. Its bits wrap at 32 bits. -/
def hexDecode (input : List Nat) : Option (BitVec 32) :=
  input.foldlM (fun acc byte =>
    let (digit, valid) := GoLean.Strconv.unhex (UInt8.ofNat byte)
    if valid then some ((acc <<< 4) ||| BitVec.ofNat 32 digit) else none) 0

/-- Go 1.27.0 html/template/css.go:149–155. -/
def isCSSSpace (c : Nat) : Bool := [9, 10, 12, 13, 32].contains c

/-- Go 1.27.0 html/template/css.go:128–146. -/
def skipCSSSpace : List Nat → List Nat
  | 13 :: 10 :: rest => rest
  | head :: rest => if isCSSSpace head then rest else head :: rest
  | [] => []

private def decodeLoop : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, first :: rest =>
    if first != 92 then first :: decodeLoop fuel rest
    else match rest with
    | [] => []
    | next :: _ =>
      if isHex next then
        let digits := (rest.take 6).takeWhile isHex
        let value := (hexDecode digits).getD 0 |>.toNat
        let tooLarge := value > 0x10ffff
        let rune := if tooLarge then value / 16 else value
        let width := if tooLarge then digits.length - 1 else digits.length
        GoLean.Unicode.Utf8.appendRune [] rune ++ decodeLoop fuel (skipCSSSpace (rest.drop width))
      else
        let width := (GoLean.Unicode.Utf8.decodeRuneInString rest).2
        rest.take width ++ decodeLoop fuel (rest.drop width)

/-- Go 1.27.0 html/template/css.go:58–101. The second component reports
whether the output retains the input backing array. -/
def decodeCSS (input : List Nat) : List Nat × Bool :=
  if input.contains 92 then (decodeLoop input.length input, false) else (input, true)

theorem isCSSNmchar_surrogate (rune : Int) (low : 0xd800 ≤ rune) (high : rune ≤ 0xdfff) :
    isCSSNmchar rune = false := by
  simp [isCSSNmchar]
  omega

theorem endsWithCSSKeyword_tooShort (input keyword : List Nat)
    (short : input.length < keyword.length) : endsWithCSSKeyword input keyword = false := by
  simp [endsWithCSSKeyword, short]

theorem decodeCSS_unchanged (input : List Nat) (ordinary : input.contains 92 = false) :
    decodeCSS input = (input, true) := by
  unfold decodeCSS
  rw [ordinary]
  rfl

theorem isHex_byte (byte : UInt8) :
    isHex byte.toNat = true ↔
      (48 ≤ byte.toNat ∧ byte.toNat ≤ 57) ∨
      (65 ≤ byte.toNat ∧ byte.toNat ≤ 70) ∨ (97 ≤ byte.toNat ∧ byte.toNat ≤ 102) := by
  simpa [isHex] using GoLean.Strconv.unhex_spec byte

theorem hexDecode_allOnes :
    hexDecode [70, 70, 70, 70, 70, 70, 70, 70] = some 0xffffffff := by decide

theorem skipCSSSpace_crlf (tail : List Nat) :
    skipCSSSpace (13 :: 10 :: tail) = tail := rfl

theorem isCSSSpace_verticalTab : isCSSSpace 11 = false := rfl

end GoLean.Html.Template.CSSLexical
