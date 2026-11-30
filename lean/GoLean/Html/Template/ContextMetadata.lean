import GoLean.Html.Template.JSContext

namespace GoLean.Html.Template.ContextMetadata

open GoLean.Html.Template.JSContext (jsCtxString)

private def enumString (name joined : String) (edges : Array Nat) (value : BitVec 8) : String :=
  let i := value.toNat
  if i + 1 ≥ edges.size then name ++ "(" ++ toString i ++ ")"
  else String.ofList ((joined.toList.drop edges[i]!).take (edges[i + 1]! - edges[i]!))

/-- Go 1.27.0 html/template/attr_string.go:20–30. -/
def attrString (value : BitVec 8) : String :=
  enumString "attr" "attrNoneattrScriptattrScriptTypeattrStyleattrURLattrSrcsetattrMetaContent"
    #[0, 8, 18, 32, 41, 48, 58, 73] value

/-- Go 1.27.0 html/template/delim_string.go:17–27. -/
def delimString (value : BitVec 8) : String :=
  enumString "delim" "delimNonedelimDoubleQuotedelimSingleQuotedelimSpaceOrTagEnd"
    #[0, 9, 25, 41, 59] value

/-- Go 1.27.0 html/template/element_string.go:19–29. -/
def elementString (value : BitVec 8) : String :=
  enumString "element" "elementNoneelementScriptelementStyleelementTextareaelementTitleelementMeta"
    #[0, 11, 24, 36, 51, 63, 74] value

/-- Go 1.27.0 html/template/urlpart_string.go:17–27. -/
def urlPartString (value : BitVec 8) : String :=
  enumString "urlPart" "urlPartNoneurlPartPreQueryurlPartQueryOrFragurlPartUnknown"
    #[0, 11, 26, 44, 58] value

/-- Go 1.27.0 html/template/state_string.go:44–54. -/
def stateString (value : BitVec 8) : String :=
  enumString "state"
    ("stateTextstateTagstateAttrNamestateAfterNamestateBeforeValuestateHTMLCmtstateRCDATA" ++
     "stateAttrstateURLstateSrcsetstateJSstateJSDqStrstateJSSqStrstateJSTmplLitstateJSRegexp" ++
     "stateJSBlockCmtstateJSLineCmtstateJSHTMLOpenCmtstateJSHTMLCloseCmtstateCSSstateCSSDqStr" ++
     "stateCSSSqStrstateCSSDqURLstateCSSSqURLstateCSSURLstateCSSBlockCmtstateCSSLineCmt" ++
     "stateErrorstateMetaContentstateMetaContentURLstateDead")
    #[0, 9, 17, 30, 44, 60, 72, 83, 92, 100, 111, 118, 130, 142, 156, 169, 184, 198,
      216, 235, 243, 256, 269, 282, 295, 306, 322, 337, 347, 363, 382, 391] value

structure Context where
  state : BitVec 8 := 0
  delim : BitVec 8 := 0
  urlPart : BitVec 8 := 0
  jsCtx : BitVec 8 := 0
  braceDepth : Option (List Int) := none
  attr : BitVec 8 := 0
  element : BitVec 8 := 0
  errorIdentity : Option Nat := none
  errorText : String := ""
  nodeIdentity : Option Nat := none

private def renderDepth (depth : List Int) : String :=
  "[" ++ String.intercalate " " (depth.map toString) ++ "]"

/-- Go 1.27.0 html/template/context.go:36–42. The error callback is projected
to its formatted value. A nil error interface prints as <nil>. -/
def contextString (c : Context) : String :=
  let err := if c.errorIdentity.isSome then c.errorText else "<nil>"
  "{" ++ String.intercalate " " [stateString c.state, delimString c.delim, urlPartString c.urlPart,
    jsCtxString c.jsCtx, renderDepth (c.braceDepth.getD []), attrString c.attr, elementString c.element, err] ++ "}"

/-- Go 1.27.0 html/template/context.go:45–54. Nil and empty depths compare
equally. The parse node is ignored. -/
def contextEq (c d : Context) : Bool :=
  c.state == d.state && c.delim == d.delim && c.urlPart == d.urlPart &&
  c.jsCtx == d.jsCtx && c.braceDepth.getD [] == d.braceDepth.getD [] &&
  c.attr == d.attr && c.element == d.element && c.errorIdentity == d.errorIdentity

private def ifNonzero (code : BitVec 8) (render : BitVec 8 → String) : String :=
  if code == 0 then "" else "_" ++ render code

/-- Go 1.27.0 html/template/context.go:58–82. Template names retain their
raw Go string bytes, including malformed UTF-8. -/
def contextMangle (c : Context) (name : List Nat) : List Nat :=
  if c.state == 0 then name
  else
    let depth := (c.braceDepth.map fun ds => "_jsBraceDepth(" ++ renderDepth ds ++ ")").getD ""
    let suffix := "$htmltemplate_" ++ stateString c.state ++ ifNonzero c.delim delimString ++
      ifNonzero c.urlPart urlPartString ++ ifNonzero c.jsCtx jsCtxString ++ depth ++
      ifNonzero c.attr attrString ++ ifNonzero c.element elementString
    name ++ suffix.toUTF8.data.toList.map UInt8.toNat

structure ContextClone where
  value : Context
  independentDepthCells : Bool

/-- Go 1.27.0 html/template/context.go:85–90. Cloning preserves identity
of the other fields and independently copies nonempty brace-depth storage. -/
def contextClone (c : Context) : ContextClone :=
  ⟨c, !(c.braceDepth.getD []).isEmpty⟩

/-- Go 1.27.0 html/template/context.go:181–187. -/
def isComment (s : BitVec 8) : Bool := [5, 15, 16, 17, 18, 25, 26].contains s

/-- Go 1.27.0 html/template/context.go:190–196. -/
def isInTag (s : BitVec 8) : Bool := [1, 2, 3, 4, 7].contains s

/-- Go 1.27.0 html/template/context.go:201–209. -/
def isInScriptLiteral (s : BitVec 8) : Bool := [11, 12, 13, 14].contains s

theorem attrString_unknown (value : BitVec 8) (outside : 7 ≤ value.toNat) :
    attrString value = "attr(" ++ toString value.toNat ++ ")" := by
  have beyond : 8 ≤ value.toNat + 1 := by omega
  simp [attrString, enumString, beyond]

theorem delimString_unknown (value : BitVec 8) (outside : 4 ≤ value.toNat) :
    delimString value = "delim(" ++ toString value.toNat ++ ")" := by
  have beyond : 5 ≤ value.toNat + 1 := by omega
  simp [delimString, enumString, beyond]

theorem elementString_unknown (value : BitVec 8) (outside : 6 ≤ value.toNat) :
    elementString value = "element(" ++ toString value.toNat ++ ")" := by
  have beyond : 7 ≤ value.toNat + 1 := by omega
  simp [elementString, enumString, beyond]

theorem urlPartString_unknown (value : BitVec 8) (outside : 4 ≤ value.toNat) :
    urlPartString value = "urlPart(" ++ toString value.toNat ++ ")" := by
  have beyond : 5 ≤ value.toNat + 1 := by omega
  simp [urlPartString, enumString, beyond]

theorem stateString_unknown (value : BitVec 8) (outside : 31 ≤ value.toNat) :
    stateString value = "state(" ++ toString value.toNat ++ ")" := by
  have beyond : 32 ≤ value.toNat + 1 := by omega
  simp [stateString, enumString, beyond]

set_option maxRecDepth 8192 in
theorem contextString_zero :
    contextString {} = "{stateText delimNone urlPartNone jsCtxRegexp [] attrNone elementNone <nil>}" := rfl

theorem contextEq_nilDepth (c : Context) :
    contextEq { c with braceDepth := none } { c with braceDepth := some [] } = true := by
  simp [contextEq]

theorem contextMangle_text (c : Context) (name : List Nat) (text : c.state = 0) :
    contextMangle c name = name := by simp [contextMangle, text]

theorem contextClone_preserves (c : Context) : (contextClone c).value = c := rfl

theorem isComment_jsComment : isComment 15 = true ∧ isComment 14 = false := by decide

theorem isInTag_attrOnly : isInTag 7 = true ∧ isInTag 8 = false := by decide

theorem isInScriptLiteral_regex : isInScriptLiteral 14 = true ∧ isInScriptLiteral 15 = false := by decide

end GoLean.Html.Template.ContextMetadata
