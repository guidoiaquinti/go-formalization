import GoLean.Encoding.Json.Wire.Diagnostics
import GoLean.Encoding.Json.Wire.QuotedText
import GoLean.Unicode.Utf8.FullRune

namespace GoLean.Encoding.Json.Wire.StringRead

open GoLean.Encoding.Json.Wire (invalidTextError newInvalidCharacterError newInvalidEscapeSequenceError)
open QuotedText
open GoLean.Unicode.Utf8 (decodeRuneInString fullRune appendRune)

inductive Issue where
  | ok | eof | utf8 | syntax (message : List Nat)
  deriving DecidableEq

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def startIssue (input : List Nat) : Issue :=
  .syntax (invalidTextError (newInvalidCharacterError input (ascii "at start of string (expecting '\"')")))
private def controlIssue (input : List Nat) : Issue :=
  .syntax (invalidTextError (newInvalidCharacterError input (ascii "in string (expecting non-control character)")))
private def trailingIssue (input : List Nat) : Issue :=
  .syntax (invalidTextError (newInvalidCharacterError input (ascii "after string value")))
private def escapeIssue (input : List Nat) : Issue :=
  .syntax (invalidTextError (newInvalidEscapeSequenceError input))

private inductive Piece where
  | boundary
  | raw (width : Nat)
  | decoded (value width flags : Nat)
  | malformedUTF8
  | issue (reason : Issue) (flags : Nat)

private def shortEscape : Nat → Option Nat
  | 34 => some 34
  | 92 => some 92
  | 47 => some 47
  | 98 => some 8
  | 102 => some 12
  | 110 => some 10
  | 114 => some 13
  | 116 => some 9
  | _ => none

private def parseEscape (input : List Nat) : Piece :=
  match input[1]? with
  | none => .issue .eof 1
  | some 117 =>
    if input.length < 6 then
      if hasEscapedUTF16Prefix input false then .issue .eof 1
      else .issue (escapeIssue input) 3
    else
      let hex := (input.drop 2).take 4
      match parseHexUint16 hex with
      | none => .issue (escapeIssue (input.take 6)) 3
      | some value =>
        let nonCanonical := value ≥ 32 || [8,9,10,12,13].contains value ||
          hex.any (fun b => 65 ≤ b && b ≤ 70)
        .decoded value 6 (if nonCanonical then 3 else 1)
  | some b =>
    match shortEscape b with
    | none => .issue (escapeIssue (input.take 2)) 3
    | some value => .decoded value 2 (if b == 47 then 3 else 1)

private def piece (input : List Nat) : Piece :=
  match input.head? with
  | none => .issue .eof 0
  | some 34 => .boundary
  | some 92 => parseEscape input
  | some byte =>
    if byte < 32 then .issue (controlIssue input) 3
    else if byte < 128 then .raw 1
    else
      let (_, width) := decodeRuneInString input
      if width > 1 then .raw width
      else if fullRune input then .malformedUTF8
      else .issue .eof 0

private def surrogate (x : Nat) : Bool := 0xd800 ≤ x && x ≤ 0xdfff

private def nextSurrogate (input : List Nat) (high : Nat) : Except Issue Nat :=
  let rest := input.drop 6
  if rest.length < 6 then
    .error (if hasEscapedUTF16Prefix rest true then .eof else escapeIssue input)
  else
    match parseHexUint16 ((rest.drop 2).take 4) with
    | some low =>
      if ([92,117] : List Nat).isPrefixOf rest && high < 0xdc00 && 0xdc00 ≤ low && low ≤ 0xdfff then
        .ok (0x10000 + (high - 0xd800) * 1024 + low - 0xdc00)
      else .error (escapeIssue (input.take 12))
    | none => .error (escapeIssue (input.take 12))

structure Consumed where
  position : Nat
  flags : Nat
  issue : Issue
  deriving DecidableEq

private def consume (strict : Bool) : Nat → List Nat → Nat → Nat → Consumed
  | 0, _, n, flags => ⟨n, flags, .eof⟩
  | fuel + 1, input, n, flags =>
    match piece input with
    | .boundary => ⟨n + 1, flags, .ok⟩
    | .raw width => consume strict fuel (input.drop width) (n + width) flags
    | .malformedUTF8 =>
      if strict then ⟨n, flags ||| 3, .utf8⟩
      else consume strict fuel (input.drop 1) (n + 1) (flags ||| 3)
    | .issue err marks => ⟨n, flags ||| marks, err⟩
    | .decoded value width marks =>
      if strict && width == 6 && surrogate value then
        match nextSurrogate input value with
        | .error err => ⟨n, flags ||| marks, err⟩
        | .ok _ => consume strict fuel (input.drop 12) (n + 12) (flags ||| marks)
      else consume strict fuel (input.drop width) (n + width) (flags ||| marks)

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:123–251.
Resumption starts from a cursor produced by an earlier truncated scan. -/
def consumeStringResumable (flags : Nat) (input : List Nat) (offset : Nat) (strict : Bool) : Consumed :=
  if offset > 0 then consume strict (input.length + 1) (input.drop offset) offset flags
  else
    match input with
    | [] => ⟨0, flags, .eof⟩
    | 34 :: rest => consume strict (input.length + 1) rest 1 flags
    | _ => ⟨0, flags, startIssue input⟩

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:117–119. -/
def consumeString (flags : Nat) (input : List Nat) (strict : Bool) : Consumed :=
  consumeStringResumable flags input 0 strict

private def unquote : Nat → List Nat → Issue → List Nat × Issue
  | 0, _, _ => ([], .eof)
  | fuel + 1, input, previous =>
    let read := fun width bytes warning =>
      let (rest, result) := unquote fuel (input.drop width) warning
      (bytes ++ rest, result)
    match piece input with
    | .boundary => if input.length == 1 then ([], previous) else ([], trailingIssue (input.drop 1))
    | .raw width => read width (input.take width) previous
    | .malformedUTF8 => read 1 [239,191,189] .utf8
    | .issue err _ => ([], err)
    | .decoded value width _ =>
      if width == 6 && surrogate value then
        match nextSurrogate input value with
        | .error .eof => ([239,191,189], .eof)
        | .error err => read width [239,191,189] err
        | .ok rune => read 12 (appendRune [] (Int.ofNat rune)) previous
      else read width (appendRune [] (Int.ofNat value)) previous

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:257–387. -/
def appendUnquote (dst input : List Nat) : List Nat × Issue :=
  match input with
  | [] => (dst, .eof)
  | 34 :: rest =>
    let (output, issue) := unquote (input.length + 1) rest .ok
    (dst ++ output, issue)
  | _ => (dst, startIssue input)

/-- Go 1.27.0 encoding/json/internal/jsonwire/decode.go:413–421.
The Boolean records whether the result is an alias of the source. -/
def unquoteMayCopy (input : List Nat) (verbatim : Bool) : List Nat × Bool :=
  if verbatim then ((input.drop 1).take (input.length - 2), true)
  else ((appendUnquote [] input).1, false)

inductive PublicIssue where
  | ok | syntactic (issue : Issue)
  deriving DecidableEq

/-- Go 1.27.0 encoding/json/jsontext/quote.go:35–41. -/
def textAppendUnquote (dst input : List Nat) : List Nat × PublicIssue :=
  let (bytes, err) := appendUnquote dst input
  (bytes, if err == .ok then .ok else .syntactic err)

private def preserveEscapes (html js : Bool) : Nat → List Nat → List Nat
  | 0, _ | _, [] => []
  | fuel + 1, input@(byte :: rest) =>
    if byte < 128 then
      (if html && [38,60,62].contains byte then appendEscapedASCII [] (BitVec.ofNat 8 byte) else [byte])
        ++ preserveEscapes html js fuel rest
    else
      let (rune, width) := decodeRuneInString input
      (if js && [0x2028,0x2029].contains rune then appendEscapedUnicode [] (Int.ofNat rune)
        else input.take width) ++ preserveEscapes html js fuel (input.drop width)

/-- Go 1.27.0 encoding/json/internal/jsonwire/encode.go:150–200. -/
def reformatString (dst input : List Nat) (html js allow preserve : Bool) : List Nat × Nat × Issue :=
  let result := consumeString 0 input (!allow)
  if result.issue != .ok then (dst, result.position, result.issue)
  else
    let raw := input.take result.position
    let bytes :=
      if !html && !js && ((result.flags &&& 2) == 0 || preserve) then dst ++ raw
      else if preserve then dst ++ preserveEscapes html js raw.length raw
      else (appendQuote dst (appendUnquote [] raw).1 html js allow).1
    (bytes, result.position, .ok)

theorem consumeString_empty (flags : Nat) (strict : Bool) :
    consumeString flags [] strict = ⟨0, flags, .eof⟩ := rfl

theorem consumeStringResumable_opener (flags : Nat) (strict : Bool) :
    consumeStringResumable flags [34] 1 strict = ⟨1, flags, .eof⟩ := by
  change (⟨1, flags ||| 0, .eof⟩ : Consumed) = ⟨1, flags, .eof⟩
  simp

theorem appendUnquote_empty (dst : List Nat) : appendUnquote dst [] = (dst, .eof) := rfl

theorem unquoteMayCopy_verbatim (input : List Nat) :
    unquoteMayCopy input true = ((input.drop 1).take (input.length - 2), true) := rfl

theorem textAppendUnquote_empty (dst : List Nat) :
    textAppendUnquote dst [] = (dst, .syntactic .eof) := rfl

theorem reformatString_emptyLiteral (dst : List Nat) :
    reformatString dst [34,34] false false false false = (dst ++ [34,34], 2, .ok) := rfl

end GoLean.Encoding.Json.Wire.StringRead
