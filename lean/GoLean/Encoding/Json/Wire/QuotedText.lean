import GoLean.Strconv.QuoteRune
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Encoding.Json.Wire.QuotedText

open GoLean.Strconv.QuoteRune (hexDigits)
open GoLean.Unicode.Utf8 (decodeRuneInString)

private def hexValue (b : Nat) : Option Nat :=
  if 48 ≤ b && b ≤ 57 then some (b - 48)
  else if 65 ≤ b && b ≤ 70 then some (b - 55)
  else if 97 ≤ b && b ≤ 102 then some (b - 87)
  else none

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:568–586. -/
def parseHexUint16 (input : List Nat) : Option Nat :=
  if input.length != 4 then none else
  input.foldlM (fun n b => (hexValue b).map fun digit => 16 * n + digit) 0

private def eligible (lower : Bool) (index b : Nat) : Bool :=
  match index with
  | 0 => b == 92
  | 1 => b == 117
  | 2 => if lower then b == 100 || b == 68 else (hexValue b).isSome
  | 3 => if lower then ([99,100,101,102,67,68,69,70].contains b) else (hexValue b).isSome
  | 4 | 5 => (hexValue b).isSome
  | _ => true

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:390–407. -/
def hasEscapedUTF16Prefix (input : List Nat) (lower : Bool) : Bool :=
  input.zipIdx.all fun (b, i) => eligible lower i b

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:142–146. -/
def appendEscapedUTF16 (dst : List Nat) (x : BitVec 16) : List Nat :=
  dst ++ [92,117] ++ hexDigits 4 x.toNat

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:112–130. -/
def appendEscapedASCII (dst : List Nat) (c : BitVec 8) : List Nat :=
  match c.toNat with
  | 34 => dst ++ [92,34]
  | 92 => dst ++ [92,92]
  | 8 => dst ++ [92,98]
  | 12 => dst ++ [92,102]
  | 10 => dst ++ [92,110]
  | 13 => dst ++ [92,114]
  | 9 => dst ++ [92,116]
  | _ => appendEscapedUTF16 dst (c.zeroExtend 16)

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:132–140. -/
def appendEscapedUnicode (dst : List Nat) (r : Int) : List Nat :=
  if 0x10000 ≤ r && r ≤ 0x10ffff then
    let n := (r - 0x10000).toNat
    appendEscapedUTF16 (appendEscapedUTF16 dst (BitVec.ofNat 16 (0xd800 + n / 1024)))
      (BitVec.ofNat 16 (0xdc00 + n % 1024))
  else appendEscapedUTF16 dst (BitVec.ofInt 16 r)

private def quoted (html js : Bool) : Nat → List Nat → List Nat × Bool
  | 0, _ | _, [] => ([], false)
  | fuel + 1, b :: bs =>
    if b < 128 then
      let (rest, invalid) := quoted html js fuel bs
      let escape := b < 32 || b == 34 || b == 92 || html && [38,60,62].contains b
      ((if escape then appendEscapedASCII [] (BitVec.ofNat 8 b) else [b]) ++ rest, invalid)
    else
      let input := b :: bs
      let (r, width) := decodeRuneInString input
      let (rest, invalid) := quoted html js fuel (input.drop width)
      if r == 0xfffd && width == 1 then ([239,191,189] ++ rest, true)
      else if js && [0x2028,0x2029].contains r then (appendEscapedUnicode [] (Int.ofNat r) ++ rest, invalid)
      else (input.take width ++ rest, invalid)

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:65–110.
The Boolean result reports the invalid UTF-8 sentinel. Storage allocation
is projected away for disjoint inputs. -/
def appendQuote (dst input : List Nat) (html js allowInvalid : Bool) : List Nat × Bool :=
  let (content, invalid) := quoted html js input.length input
  (dst ++ [34] ++ content ++ [34], invalid && !allowInvalid)

inductive PublicQuoteStatus where
  | ok
  | syntacticInvalidUTF8
  deriving DecidableEq

/-- Go 1.27.0 encoding/json/jsontext/quote.go:20–26. -/
def textAppendQuote (dst input : List Nat) : List Nat × PublicQuoteStatus :=
  let (result, invalid) := appendQuote dst input false false false
  (result, if invalid then .syntacticInvalidUTF8 else .ok)

theorem parseHexUint16_zero : parseHexUint16 [48,48,48,48] = some 0 := rfl

theorem hasEscapedUTF16Prefix_empty (lower : Bool) : hasEscapedUTF16Prefix [] lower = true := rfl

theorem appendEscapedUTF16_zero (dst : List Nat) :
    appendEscapedUTF16 dst 0 = dst ++ [92,117,48,48,48,48] := by
  rw [appendEscapedUTF16, List.append_assoc]
  change dst ++ ([92,117] ++ hexDigits 4 0) = dst ++ [92,117,48,48,48,48]
  have escape : [92,117] ++ hexDigits 4 0 = [92,117,48,48,48,48] := by decide
  rw [escape]

theorem appendEscapedASCII_quote (dst : List Nat) :
    appendEscapedASCII dst 34 = dst ++ [92,34] := rfl

theorem appendEscapedUnicode_supplement :
    appendEscapedUnicode [] 0x10000 = [92,117,100,56,48,48,92,117,100,99,48,48] := by decide

theorem appendQuote_empty (dst : List Nat) (html js allowInvalid : Bool) :
    appendQuote dst [] html js allowInvalid = (dst ++ [34,34], false) := by
  simp [appendQuote, quoted, List.append_assoc]

theorem textAppendQuote_invalid : (textAppendQuote [] [128,255]).2 = .syntacticInvalidUTF8 := rfl

end GoLean.Encoding.Json.Wire.QuotedText
