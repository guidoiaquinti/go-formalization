import GoLean.Html.Template.JSContext
import GoLean.Encoding.Json.Wire.QuotedText
import GoLean.Strings.ReplaceAll
import GoLean.Unicode.Utf8.DecodeLastRune

namespace GoLean.Html.Template.ScriptValue

abbrev Bytes := List Nat

inductive Argument where
  | script (data : Bytes)
  | scriptString (data : Bytes)
  | text (data : Bytes)
  | number (number : Int)
  | boolean (value : Bool)
  | null
  | marshaled (raw : Except Bytes Bytes)

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat
private def quote (b : Bytes) : Bytes :=
  (GoLean.Encoding.Json.Wire.QuotedText.appendQuote [] b true true true).1

private def scriptWidth (data : Bytes) : List Nat → Nat → Nat
  | [], offset => offset
  | c :: rest, offset =>
    let (r,width) := GoLean.Unicode.Utf8.decodeRuneInString (data.drop offset)
    if r == c || r == c-32 || (c == 115 && r == 383) then
      scriptWidth data rest (offset+width)
    else 0

private def scriptMarkers : Nat → Bytes → Bytes
  | 0, rest => rest
  | _+1, [] => []
  | fuel+1, 60 :: rest =>
    let closing := rest.head? == some 47
    let body := if closing then rest.drop 1 else rest
    let width := scriptWidth body (ascii "script") 0
    if width != 0 then
      ascii (if closing then "\\x3C/script" else "\\x3Cscript") ++
        scriptMarkers fuel (body.drop width)
    else 60 :: scriptMarkers fuel rest
  | fuel+1, b :: rest => b :: scriptMarkers fuel rest

private def formatError (message : Bytes) : Bytes :=
  let normalized := scriptMarkers message.length message
  let comments := GoLean.Strings.replaceAll normalized (ascii "*/") (ascii "* /")
  let comments := GoLean.Strings.replaceAll comments (ascii "<!--") (ascii "\\x3C!--")
  ascii " /* " ++ comments ++ ascii " */null "

private def marshal (value : Argument) : Except Bytes Bytes :=
  match value with
  | .text data => .ok (quote data)
  | .number n => .ok (ascii (toString n))
  | .boolean b => .ok (ascii (toString b))
  | .null => .ok (ascii "null")
  | .marshaled r => r
  | .script data | .scriptString data => .ok data

private def wrap (raw : Bytes) : Bytes :=
  if raw.isEmpty then ascii " null " else
  let first := (GoLean.Unicode.Utf8.decodeRuneInString raw).1
  let last := (GoLean.Unicode.Utf8.decodeLastRune raw).1
  let pad := JSContext.isJSIdentPart (Int.ofNat first) || JSContext.isJSIdentPart (Int.ofNat last)
  let data := GoLean.Strings.replaceAll raw (ascii "\u2028") (ascii "\\u2028")
  let data := GoLean.Strings.replaceAll data (ascii "\u2029") (ascii "\\u2029")
  if pad then 32 :: data ++ [32] else data

/-- Go 1.27.0 html/template/js.go:152. Variadic and Stringer inputs are
projected to their formatted string. Custom JSON marshaling is represented
by the raw result or wrapped error from json.Marshal. -/
def jsValEscaper (value : Argument) : Bytes :=
  match value with
  | .script data => data
  | .scriptString data => 34 :: data ++ [34]
  | other =>
    match marshal other with
    | .ok raw => wrap raw
    | .error reason => formatError reason

theorem jsValEscaper_trusted (data : Bytes) : jsValEscaper (.script data) = data := rfl

end GoLean.Html.Template.ScriptValue
