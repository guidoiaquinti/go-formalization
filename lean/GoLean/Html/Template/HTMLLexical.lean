import GoLean.Strconv.QuoteString
import GoLean.Strings.EqualFold

namespace GoLean.Html.Template.HTMLLexical

private def ascii (s : String) : List Nat :=
  s.toUTF8.data.toList.map UInt8.toNat

private def inRange (low high b : Nat) : Bool := low ≤ b && b ≤ high

/-- Go 1.27.0 html/template/transition.go:685–687. -/
def asciiAlpha (b : Nat) : Bool := inRange 65 90 b || inRange 97 122 b

/-- Go 1.27.0 html/template/transition.go:690–692. -/
def asciiAlphaNum (b : Nat) : Bool := asciiAlpha b || inRange 48 57 b

/-- Go 1.27.0 html/template/url.go:173–179. The ASCII whitespace bitmap is expanded. -/
def isHTMLSpace (b : Nat) : Bool := [9, 10, 12, 13, 32].contains b

/-- Go 1.27.0 html/template/url.go:173–183. The bitmap is expanded into its two classes. -/
def isHTMLSpaceOrASCIIAlnum (b : Nat) : Bool := isHTMLSpace b || asciiAlphaNum b

/-- Go 1.27.0 html/template/transition.go:717–727. -/
def eatWhiteSpace (s : List Nat) (i : Nat) : Nat :=
  min i s.length + ((s.drop i).takeWhile isHTMLSpace).length

private def tagTail : List Nat → Nat
  | b :: c :: rest =>
    if asciiAlphaNum b then 1 + tagTail (c :: rest)
    else if (b == 45 || b == 58) && asciiAlphaNum c then 2 + tagTail rest
    else 0
  | [b] => if asciiAlphaNum b then 1 else 0
  | [] => 0

private def tagType (s : List Nat) : Nat :=
  if s == ascii "script" then 1
  else if s == ascii "style" then 2
  else if s == ascii "textarea" then 3
  else if s == ascii "title" then 4
  else if s == ascii "meta" then 5
  else 0

/-- Go 1.27.0 html/template/transition.go:678–713, with a valid starting offset. -/
def eatTagName (s : List Nat) (i : Nat) : Nat × Nat :=
  match s.drop i with
  | [] => (i, 0)
  | b :: rest =>
    if asciiAlpha b then
      let length := 1 + tagTail rest
      let lower := fun c => if inRange 65 90 c then c + 32 else c
      (i + length, tagType (((b :: rest).take length).map lower))
    else (i, 0)

private def runeWidth (s : List Nat) : Nat :=
  (GoLean.Unicode.Utf8.decodeRuneInString s).2

private def runePrefixLength : Nat → List Nat → Nat
  | 0, _ | _, [] => 0
  | fuel + 1, b :: bs =>
    let width := runeWidth (b :: bs)
    width + runePrefixLength fuel ((b :: bs).drop width)

/-- Go 1.27.0 html/template/transition.go:659–675, with a valid starting offset.
Returns the index and exact diagnostic bytes; a nonempty diagnostic means ErrBadHTML. -/
def eatAttrName (s : List Nat) (i : Nat) : Int × List Nat :=
  let ordinary := fun b => !isHTMLSpace b && ![61, 62, 39, 34, 60].contains b
  let endIndex := i + ((s.drop i).takeWhile ordinary).length
  match s[endIndex]? with
  | some b => if [39, 34, 60].contains b then
      let diagnostic := GoLean.Strconv.QuoteString.quote [b] ++ ascii " in attribute name: " ++
        GoLean.Strconv.QuoteString.quote (s.take (runePrefixLength 32 s))
      (-1, diagnostic)
    else (Int.ofNat endIndex, [])
  | none => (Int.ofNat endIndex, [])

private def indexEnd (tag : List Nat) : Nat → Nat → List Nat → Int
  | 0, _, _ | _, _, [] => -1
  | fuel + 1, index, 60 :: 47 :: rest =>
    let width := tag.length
    if width ≤ rest.length && GoLean.Strings.equalFold tag (rest.take width) then
      if (rest[width]?).any ([62, 32, 9, 10, 12, 47].contains ·) then Int.ofNat index
      else indexEnd tag fuel (index + 2 + width) (rest.drop width)
    else indexEnd tag fuel (index + 2) rest
  | fuel + 1, index, _ :: rest => indexEnd tag fuel (index + 1) rest

/-- Go 1.27.0 html/template/transition.go:219–223,242–264. -/
def indexTagEnd (s tag : List Nat) : Int := indexEnd tag s.length 0 s

private def matchScript (s : List Nat) : Nat :=
  let width := runePrefixLength 6 s
  if GoLean.Strings.equalFold (s.take width) (ascii "script") then width else 0

private def scriptMarker (s : List Nat) : Nat :=
  match s with
  | 33 :: 45 :: 45 :: _ => 3
  | 47 :: rest =>
    let width := matchScript rest
    if width == 0 then 0 else width + 1
  | _ => matchScript s

private def scanMarkers (replace : Bool) : Nat → List Nat → Bool × List Nat
  | 0, s => (false, s)
  | _, [] => (false, [])
  | fuel + 1, b :: bs =>
    let width := if b == 60 then scriptMarker bs else 0
    if width == 0 then
      let (found, rest) := scanMarkers replace fuel bs
      (found, b :: rest)
    else if !replace then (true, [])
    else
      let (_, rest) := scanMarkers replace fuel (bs.drop width)
      (true, ascii "\\x3C" ++ bs.take width ++ rest)

/-- Go 1.27.0 html/template/escape.go:744–750. -/
def containsSpecialScriptTag (s : List Nat) : Bool := (scanMarkers false s.length s).1

/-- Go 1.27.0 html/template/escape.go:744–754. -/
def escapeSpecialScriptTags (s : List Nat) : List Nat := (scanMarkers true s.length s).2

private def attrTypes : List (List String × Nat) := [
  (["accept", "alt", "autocomplete", "autofocus", "autoplay", "border",
     "checked", "class", "cols", "colspan", "contenteditable", "contextmenu",
     "controls", "coords", "datetime", "default", "dir", "dirname",
     "disabled", "draggable", "dropzone", "for", "formtarget", "headers",
     "height", "hidden", "high", "hreflang", "id", "ismap",
     "kind", "label", "lang", "list", "loop", "low",
     "max", "maxlength", "media", "mediagroup", "min", "multiple",
     "name", "open", "optimum", "placeholder", "preload", "pubdate",
     "radiogroup", "readonly", "required", "reversed", "rows", "rowspan",
     "spellcheck", "scope", "scoped", "seamless", "selected", "shape",
     "size", "sizes", "span", "srclang", "start", "step",
     "tabindex", "target", "title", "width", "wrap"], 0),
  (["style"], 1),
  (["srcdoc"], 2),
  (["action", "archive", "background", "cite", "classid", "codebase",
     "data", "formaction", "href", "icon", "longdesc", "manifest",
     "poster", "profile", "src", "usemap", "xmlns"], 6),
  (["srcset"], 7),
  (["accept-charset", "async", "challenge", "charset", "content", "crossorigin",
     "defer", "enctype", "form", "formenctype", "formmethod", "formnovalidate",
     "http-equiv", "keytype", "language", "method", "novalidate", "pattern",
     "rel", "sandbox", "type", "value"], 8)
]

private def containsBytes (needle haystack : List Nat) : Bool :=
  (List.range (haystack.length + 1)).any fun offset => needle.isPrefixOf (haystack.drop offset)

private def classifyName (name : List Nat) : Nat :=
  match attrTypes.find? (fun entry => entry.1.any (fun pattern => ascii pattern == name)) with
  | some entry => entry.2
  | none =>
    if (ascii "on").isPrefixOf name then 4
    else if ["src", "uri", "url"].any (fun part => containsBytes (ascii part) name) then 6
    else 0

/-- Go 1.27.0 html/template/attr.go:19–175. Receives raw name bytes. -/
def attrType (name : List Nat) : Nat :=
  if (ascii "data-").isPrefixOf name then classifyName (name.drop 5)
  else
    let ns := name.takeWhile (· != 58)
    if ns.length == name.length then classifyName name
    else if ns == ascii "xmlns" then 6
    else classifyName (name.drop (ns.length + 1))

theorem asciiAlpha_digit : asciiAlpha 57 = false := rfl
theorem asciiAlphaNum_digit : asciiAlphaNum 57 = true := rfl
theorem isHTMLSpace_verticalTab : isHTMLSpace 11 = false := rfl
theorem isHTMLSpaceOrASCIIAlnum_verticalTab : isHTMLSpaceOrASCIIAlnum 11 = false := rfl

theorem eatWhiteSpace_atEnd (s : List Nat) : eatWhiteSpace s s.length = s.length := by
  simp [eatWhiteSpace]

theorem eatTagName_atEnd (s : List Nat) : eatTagName s s.length = (s.length, 0) := by
  simp [eatTagName]

theorem eatAttrName_lessThan : eatAttrName [97, 60] 1 =
    (-1, ascii "\"<\" in attribute name: \"a<\"") := by decide

theorem indexTagEnd_noSeparator : indexTagEnd (ascii "</SCRIPT") (ascii "script") = -1 := by
  decide

theorem containsSpecialScriptTag_comment :
    containsSpecialScriptTag (ascii "<!--") = true := rfl

theorem escapeSpecialScriptTags_comment :
    escapeSpecialScriptTags (ascii "<!--") = ascii "\\x3C!--" := rfl

theorem attrType_xmlns : attrType (ascii "xmlns:x") = 6 := by decide

end GoLean.Html.Template.HTMLLexical
