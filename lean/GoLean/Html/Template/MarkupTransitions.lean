import GoLean.Html.Template.ContextMetadata
import GoLean.Html.Template.HTMLLexical
import GoLean.Strings.ToLower

namespace GoLean.Html.Template.MarkupTransitions

open ContextMetadata
open HTMLLexical

structure Result where
  context : Context
  used : Nat
  diagnostic : List Nat := []

private def ascii (s : String) : List Nat := s.toUTF8.data.toList.map UInt8.toNat
private def keep (c : Context) (s : List Nat) : Result := ⟨c, s.length, []⟩
private def fail (s diagnostic : List Nat) : Result :=
  ⟨{ state := 27, errorIdentity := some 2 }, s.length, diagnostic⟩

private def seek (s needle : List Nat) : Option Nat :=
  (List.range s.length).find? fun i => needle.isPrefixOf (s.drop i)

private def findTag (c : Context) (s : List Nat) : Nat → Nat → Result
  | 0, _ => keep c s
  | fuel + 1, offset =>
    match seek (s.drop offset) [60] with
    | none => keep c s
    | some relative =>
      let start := offset + relative
      if (ascii "<!--").isPrefixOf (s.drop start) then ⟨{ state := 5 }, start + 4, []⟩
      else
        let closing := s[start + 1]? == some 47
        let name := start + if closing then 2 else 1
        if name ≥ s.length then keep c s
        else
          let (used, tag) := eatTagName s name
          if used == name then findTag c s fuel name
          else ⟨{ state := 1, element := BitVec.ofNat 8 (if closing then 0 else tag) }, used, []⟩

/-- Go 1.27.0 html/template/transition.go:53–80. -/
def tText (c : Context) (s : List Nat) : Result := findTag c s s.length 0

private def attrInElement (c : Context) (name : List Nat) : BitVec 8 :=
  if c.element == 1 && name == ascii "type" then 2
  else if c.element == 5 && name == ascii "content" then 6
  else match attrType name with
  | 6 => 4
  | 1 => 3
  | 4 => 1
  | 7 => 5
  | _ => 0

/-- Go 1.27.0 html/template/transition.go:82–144. -/
def tTag (c : Context) (s : List Nat) : Except String Result :=
  let i := eatWhiteSpace s 0
  match s[i]? with
  | none => .ok (keep c s)
  | some 62 =>
    match (#[0,10,19,6,6,0] : Array (BitVec 8))[c.element.toNat]? with
    | none => .error "bounds"
    | some state =>
      .ok ⟨{ state, element := if c.element == 5 then 0 else c.element }, i+1, []⟩
  | some _ =>
    let (endIndex, diagnostic) := eatAttrName s i
    if !diagnostic.isEmpty then .ok (fail s diagnostic)
    else if endIndex == Int.ofNat i then
      .ok (fail s (ascii "expected space, attr name, or end of tag, but got " ++
        GoLean.Strconv.QuoteString.quote (s.drop i)))
    else
      let name := (s.drop i).take (endIndex.toNat - i)
      let lower := GoLean.Strings.toLower (name.map (BitVec.ofNat 8))
      let state := if endIndex == Int.ofNat s.length then 2 else 3
      .ok ⟨{ state, element := c.element, attr := attrInElement c lower }, endIndex.toNat, []⟩

/-- Go 1.27.0 html/template/transition.go:148–156. -/
def tAttrName (c : Context) (s : List Nat) : Result :=
  let (i, diagnostic) := eatAttrName s 0
  if !diagnostic.isEmpty then fail s diagnostic
  else ⟨if i == Int.ofNat s.length then c else { c with state := 3 }, i.toNat, []⟩

/-- Go 1.27.0 html/template/transition.go:159–175. -/
def tAfterName (c : Context) (s : List Nat) : Result :=
  let i := eatWhiteSpace s 0
  match s[i]? with
  | none => keep c s
  | some 61 => ⟨{ c with state := 4 }, i + 1, []⟩
  | some _ => ⟨{ c with state := 1 }, i, []⟩

/-- Go 1.27.0 html/template/transition.go:174. -/
def attrStartState (attr : BitVec 8) : Option (BitVec 8) :=
  (#[7,10,7,19,8,9,28] : Array (BitVec 8))[attr.toNat]?

/-- Go 1.27.0 html/template/transition.go:176–200. -/
def tBeforeValue (c : Context) (s : List Nat) : Except String Result :=
  let i := eatWhiteSpace s 0
  match s[i]? with
  | none => .ok (keep c s)
  | some first =>
    let (delim, used) : BitVec 8 × Nat :=
      if first == 39 then (2, i + 1) else if first == 34 then (1, i + 1) else (3, i)
    match attrStartState c.attr with
    | none => .error "bounds"
    | some state => .ok ⟨{ c with delim, state }, used, []⟩

/-- Go 1.27.0 html/template/transition.go:203–208. -/
def tHTMLCmt (c : Context) (s : List Nat) : Result :=
  match seek s (ascii "-->") with
  | none => keep c s
  | some i => ⟨{}, i + 3, []⟩

/-- Go 1.27.0 html/template/transition.go:210–238. -/
def tSpecialTagEnd (c : Context) (s : List Nat) : Except String Result :=
  if c.element == 0 || c.element == 1 && (isInScriptLiteral c.state || isComment c.state) then
    .ok (keep c s)
  else
    match (#["", "script", "style", "textarea", "title", ""] : Array String)[c.element.toNat]? with
    | none => .error "bounds"
    | some tag =>
      let i := indexTagEnd s (ascii tag)
      .ok (if i < 0 then keep c s else ⟨{}, i.toNat, []⟩)

/-- Go 1.27.0 html/template/transition.go:267–269. -/
def tAttr (c : Context) (s : List Nat) : Result := keep c s

/-- Go 1.27.0 html/template/transition.go:272–281. -/
def tURL (c : Context) (s : List Nat) : Result :=
  let part := if s.contains 35 || s.contains 63 then 2
    else if c.urlPart == 0 && eatWhiteSpace s 0 != s.length then 1 else c.urlPart
  keep { c with urlPart := part } s

/-- Go 1.27.0 html/template/transition.go:461–477. -/
def tBlockCmt (c : Context) (s : List Nat) : Except String Result :=
  match seek s (ascii "*/") with
  | none => .ok (keep c s)
  | some i =>
    if c.state == 15 then .ok ⟨{c with state := 10}, i + 2, []⟩
    else if c.state == 25 then .ok ⟨{c with state := 19}, i + 2, []⟩
    else .error (stateString c.state)

/-- Go 1.27.0 html/template/transition.go:481–511. -/
def tLineCmt (c : Context) (s : List Nat) : Except String Result :=
  let js := [16,17,18].contains c.state
  if !js && c.state != 26 then .error (stateString c.state)
  else
    let marks := if js then [[10],[13],[226,128,168],[226,128,169]] else [[10],[12],[13]]
    match (List.range s.length).find? (fun i => marks.any (·.isPrefixOf (s.drop i))) with
    | none => .ok (keep c s)
    | some i => .ok ⟨{c with state := if js then 10 else 19}, i, []⟩

/-- Go 1.27.0 html/template/transition.go:627–629. -/
def tError (c : Context) (s : List Nat) : Result := keep c s

/-- Go 1.27.0 html/template/transition.go:632–642. -/
def tMetaContent (c : Context) (s : List Nat) : Result :=
  let starts := (List.range s.length).find? fun i =>
    i + 3 < s.length &&
    GoLean.Strings.equalFold ((s.drop i).take 3) (ascii "url") &&
    s[eatWhiteSpace s (i + 3)]? == some 61
  match starts with
  | none => keep c s
  | some i => ⟨{ c with state := 29 }, eatWhiteSpace s (i + 3) + 1, []⟩

/-- Go 1.27.0 html/template/transition.go:645–654. -/
def tMetaContentURL (c : Context) (s : List Nat) : Result :=
  match s.idxOf? 59 with
  | none => keep c s
  | some i => ⟨{ c with state := 28 }, i + 1, []⟩

theorem tText_comment (c : Context) : tText c (ascii "<!--") = ⟨{ state := 5 }, 4, []⟩ := rfl

theorem tTag_meta : tTag { element := 5 } [62] = .ok ⟨{}, 1, []⟩ := rfl

theorem tAttrName_empty (c : Context) : tAttrName c [] = ⟨c, 0, []⟩ := rfl

theorem tAfterName_equals (c : Context) : tAfterName c [61] = ⟨{ c with state := 4 }, 1, []⟩ := rfl

theorem tBeforeValue_empty (c : Context) : tBeforeValue c [] = .ok ⟨c, 0, []⟩ := rfl

theorem tHTMLCmt_end (c : Context) : tHTMLCmt c (ascii "a-->") = ⟨{}, 4, []⟩ := rfl

theorem tSpecialTagEnd_plain (c : Context) (s : List Nat) (plain : c.element = 0) :
    tSpecialTagEnd c s = .ok ⟨c, s.length, []⟩ := by simp [tSpecialTagEnd, keep, plain]

theorem tAttr_retains (c : Context) (s : List Nat) : tAttr c s = ⟨c, s.length, []⟩ := rfl

theorem tURL_fragment (c : Context) : (tURL c (ascii "abc#def")).context.urlPart = 2 := rfl

theorem tBlockCmt_empty (c : Context) : tBlockCmt c [] = .ok ⟨c, 0, []⟩ := rfl

theorem tLineCmt_jsEnd : tLineCmt { state := 16 } [226,128,168] = .ok ⟨{ state := 10 }, 0, []⟩ := rfl

theorem tError_retains (c : Context) (s : List Nat) : tError c s = ⟨c, s.length, []⟩ := rfl

theorem tMetaContent_assignment (c : Context) :
    tMetaContent c (ascii "URL  =") = ⟨{ c with state := 29 }, 6, []⟩ := rfl

theorem tMetaContentURL_semicolon (c : Context) :
    tMetaContentURL c (ascii "a;b") = ⟨{ c with state := 28 }, 2, []⟩ := rfl

end GoLean.Html.Template.MarkupTransitions
