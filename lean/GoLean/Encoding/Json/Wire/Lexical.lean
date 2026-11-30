import GoLean.Unicode.Utf8.DecodeRuneInString
import Init.Data.BitVec.Basic

namespace GoLean.Encoding.Json.Wire

private def whitespace (c : Nat) : Bool := c == 32 || c == 9 || c == 13 || c == 10

def trimSuffixWhitespace (bytes : List Nat) : List Nat :=
  (bytes.reverse.dropWhile whitespace).reverse

def consumeWhitespace (bytes : List Nat) : Nat :=
  (bytes.takeWhile whitespace).length

def hasSuffixByte (bytes : List Nat) (target : Nat) : Bool :=
  bytes.getLast? == some target

def trimSuffixByte (bytes : List Nat) (target : Nat) : List Nat :=
  if hasSuffixByte bytes target then bytes.dropLast else bytes

private def consumePrefix (bytes literal : List Nat) : Nat :=
  if bytes.take literal.length == literal then literal.length else 0

def consumeNull (bytes : List Nat) : Nat := consumePrefix bytes [110, 117, 108, 108]

def consumeFalse (bytes : List Nat) : Nat := consumePrefix bytes [102, 97, 108, 115, 101]

def consumeTrue (bytes : List Nat) : Nat := consumePrefix bytes [116, 114, 117, 101]

private def escapeASCII (c : Nat) : Bool :=
  c < 32 || [34, 38, 60, 62, 92].contains c

def consumeSimpleString : List Nat → Nat
  | 34 :: rest =>
    let plain := rest.takeWhile (fun c => c < 128 && !escapeASCII c)
    if rest[plain.length]? == some 34 then plain.length + 2 else 0
  | _ => 0

def needEscape (bytes : List Nat) : Bool := scan bytes.length bytes
where
  scan : Nat → List Nat → Bool
  | fuel + 1, c :: rest =>
    if c < 128 then escapeASCII c || scan fuel rest
    else
      let (value, size) := GoLean.Unicode.Utf8.decodeRuneInString (c :: rest)
      value == 0xfffd || value == 0x2028 || value == 0x2029 ||
        scan fuel ((c :: rest).drop size)
  | _, _ => false

def joinValueFlags (width : Nat) (current incoming : Nat) : Nat :=
  (BitVec.ofNat width current ||| BitVec.ofNat width incoming).toNat

def isVerbatim (flags : Nat) : Bool := flags % 2 == 0

def isCanonical (flags : Nat) : Bool := flags / 2 % 2 == 0

theorem trimSuffixWhitespace_formFeed : trimSuffixWhitespace [97, 12, 32] = [97, 12] := rfl
theorem consumeWhitespace_verticalTab : consumeWhitespace [32, 11, 9] = 1 := rfl
theorem hasSuffixByte_empty (target : Nat) : hasSuffixByte [] target = false := rfl
theorem trimSuffixByte_once : trimSuffixByte [97, 97] 97 = [97] := rfl
theorem consumeNull_keepsFollowing : consumeNull [110, 117, 108, 108, 255] = 4 := rfl
theorem consumeFalse_short : consumeFalse [102, 97, 108, 115] = 0 := rfl
theorem consumeTrue_case : consumeTrue [84, 114, 117, 101] = 0 := rfl
theorem consumeSimpleString_html : consumeSimpleString [34, 38, 34] = 0 := rfl
theorem needEscape_ampersand : needEscape [38] = true := rfl
theorem joinValueFlags_accumulates : joinValueFlags 8 1 2 = 3 := rfl
theorem isVerbatim_otherBits : isVerbatim 2 = true := rfl
theorem isCanonical_otherBits : isCanonical 1 = true := rfl

end GoLean.Encoding.Json.Wire
