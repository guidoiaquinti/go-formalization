import GoLean.Html.Template.MarkupTransitions
import GoLean.Strconv.IntegerFormat
import GoLean.Unicode.Utf8.DecodeRuneInString

namespace GoLean.Html.Template.LiteralMarkup

abbrev Bytes := List Nat
open ContextMetadata (Context isInTag)
open MarkupTransitions

private def ascii (s : String) : Bytes := s.toUTF8.data.toList.map UInt8.toNat

structure Replacement where
  size : Nat
  entries : List (Nat × Bytes)

private def numeric (r : Nat) : Bytes := ascii s!"&#{r};"

private def plain (normalized : Bool) : List (Nat × Bytes) :=
  [(0,[239,191,189]),(34,numeric 34),(39,numeric 39),(43,numeric 43),
   (60,ascii "&lt;"),(62,ascii "&gt;")] ++
    (if normalized then [] else [(38,ascii "&amp;")])

def htmlTable (normalized : Bool) : Replacement := ⟨63,plain normalized⟩

def nospaceTable (normalized : Bool) : Replacement :=
  let basic := (plain normalized).map fun (r,p) => (r,if r == 0 then ascii "&#xfffd;" else p)
  ⟨97,basic ++ ([9,10,11,12,13,32,61,96].map fun r => (r,numeric r))⟩

private def replaceRune (table : Replacement) (allowBad : Bool) (r : Nat) : Option Bytes :=
  if r < table.size then
    ((table.entries.find? (fun p => p.1 == r)).map Prod.snd).filter (! ·.isEmpty)
  else if !allowBad && (0xfdd0 ≤ r && r ≤ 0xfdef || 0xfff0 ≤ r && r ≤ 0xffff) then
    let digits := (GoLean.Strconv.integerFormatUint (BitVec.ofNat 64 r) 16).getD []
    some (ascii "&#x" ++ digits ++ [59])
  else none

private def replaceAll (table : Replacement) (allowBad : Bool) : Nat → Bytes → Bytes
  | 0, data => data
  | _+1, [] => []
  | fuel+1, data =>
    let (r,w) := GoLean.Unicode.Utf8.decodeRuneInString data
    (replaceRune table allowBad r).getD (data.take w) ++ replaceAll table allowBad fuel (data.drop w)

/-- Go 1.27.0 html/template/html.go:144. Decodes runes with the pinned
input-byte widths and preserves the original bytes when no replacement applies. -/
def htmlReplacer (data : Bytes) (table : Replacement) (allowBad : Bool) : Bytes :=
  replaceAll table allowBad data.length data

private def fail : Bytes := ascii "ZgotmplZ"

private def transition (c : Context) (s : Bytes) : Result :=
  let state := if c.element != 0 && !isInTag c.state then 6 else c.state.toNat
  let keep : Result := ⟨c,s.length,[]⟩
  match state with
  | 0 => tText c s
  | 1 => (tTag c s).toOption.getD keep
  | 2 => tAttrName c s
  | 3 => tAfterName c s
  | 4 => (tBeforeValue c s).toOption.getD keep
  | 5 => tHTMLCmt c s
  | 6 => (tSpecialTagEnd c s).toOption.getD keep
  | 8 | 9 => tURL c s
  | 28 => tMetaContent c s
  | 29 => tMetaContentURL c s
  | _ => keep

private def isText (c : Context) : Bool := c.state == 0 || c.state == 6

private def delimiters (d : BitVec 8) : Bytes :=
  if d == 1 then [34]
  else if d == 2 then [39]
  else [32,9,10,12,13,62]

private def finish (original remain out : Bytes) (c : Context) (allText : Bool) : Bytes :=
  if allText then original else if isText c then out ++ remain else out

private def strip (original : Bytes) : Nat → Context → Bytes → Bytes → Bool → Bytes
  | 0, c, remain, out, allText => finish original remain out c allText
  | _+1, c, [], out, allText => finish original [] out c allText
  | fuel+1, c, remain, out, allText =>
    if c.delim == 0 then
      let step := transition c remain
      let consumed := remain.take step.used
      let visible :=
        if step.context.state == c.state then consumed
        else
          match consumed.reverse.idxOf? 60 with
          | none => consumed
          | some back => consumed.take (consumed.length-1-back)
      let out := if isText c then out ++ visible else out
      strip original fuel step.context (remain.drop step.used) out (allText && isText c)
    else
      let before := remain.takeWhile (fun b => !(delimiters c.delim).contains b)
      if before.length == remain.length then finish original remain out c allText
      else
        let n := before.length + if c.delim == 3 then 0 else 1
        strip original fuel { state := 1,element := c.element } (remain.drop n) out allText

/-- Go 1.27.0 html/template/html.go:181. Walks the markup contexts, using
raw-text mode for special elements. Entities and malformed bytes stay raw. -/
def stripTags (input : Bytes) : Bytes :=
  strip input (4*input.length+1) {} input [] true

structure Value where
  data : Bytes
  kind : Nat := 0

/-- Go 1.27.0 html/template/html.go:15. The argument bytes and content kind
are the result of the separately modeled stringify operation. -/
def htmlNospaceEscaper (value : Value) : Bytes :=
  if value.data.isEmpty then fail
  else if value.kind == 2 then htmlReplacer (stripTags value.data) (nospaceTable true) false
  else htmlReplacer value.data (nospaceTable false) false

/-- Go 1.27.0 html/template/html.go:27. -/
def attrEscaper (value : Value) : Bytes :=
  if value.kind == 2 then htmlReplacer (stripTags value.data) (htmlTable true) true
  else htmlReplacer value.data (htmlTable false) true

/-- Go 1.27.0 html/template/html.go:36. -/
def rcdataEscaper (value : Value) : Bytes :=
  htmlReplacer value.data (htmlTable (value.kind == 2)) true

/-- Go 1.27.0 html/template/html.go:45. -/
def htmlEscaper (value : Value) : Bytes :=
  if value.kind == 2 then value.data else htmlReplacer value.data (htmlTable false) true

private def validName (byte : Nat) : Bool :=
  48 ≤ byte && byte ≤ 57 || 97 ≤ byte && byte ≤ 122

/-- Go 1.27.0 html/template/html.go:233. -/
def htmlNameFilter (value : Value) : Bytes :=
  if value.kind == 3 then value.data
  else if value.data.isEmpty then fail
  else
    let lower := GoLean.Strings.toLower (value.data.map (BitVec.ofNat 8))
    if HTMLLexical.attrType lower == 0 && lower.all validName then lower else fail

theorem htmlReplacer_malformed :
    htmlReplacer [255] (htmlTable false) true = [255] ∧
    htmlReplacer [255] (htmlTable false) false = [38,35,120,102,102,102,100,59] := by decide

theorem stripTags_empty : stripTags [] = [] := rfl

theorem htmlNospaceEscaper_empty (kind : Nat) :
    htmlNospaceEscaper ⟨[],kind⟩ = [90,103,111,116,109,112,108,90] := rfl

theorem attrEscaper_plainQuote : attrEscaper ⟨[34],0⟩ = [38,35,51,52,59] := rfl

theorem rcdataEscaper_entity : rcdataEscaper ⟨[38],2⟩ = [38] := rfl

theorem htmlEscaper_trusted (bytes : Bytes) : htmlEscaper ⟨bytes,2⟩ = bytes := rfl

theorem htmlNameFilter_trusted (bytes : Bytes) : htmlNameFilter ⟨bytes,3⟩ = bytes := rfl

end GoLean.Html.Template.LiteralMarkup
