import GoLean.Go.Doc.Comment.IsScheme
import GoLean.Strings.Substring
import GoLean.Strings.TrimSpace

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

structure LinkDefinition where
  text : Bytes
  url : Bytes
  used : Bool := false

private def linkDelimiter (line : Bytes) : Option Nat :=
  Strings.index (line.map BitVec.toNat) [93, 58]

private def schemeSeparator (url : Bytes) : Option Nat :=
  Strings.index (url.map BitVec.toNat) [58, 47, 47]

private def indentsAt (line : Bytes) (i : Nat) : Bool :=
  line[i]? == some 32 || line[i]? == some 9

private def supportedScheme (url : Bytes) (j : Nat) : Bool :=
  isScheme ((url.take j).map (fun b => UInt8.ofNat b.toNat))

/-- Go 1.27.0, src/go/doc/comment/parse.go:671–692. Retain the raw
    link label and trim the URL. The scheme is checked without parsing the
    remainder of the URL. None represents (nil, false). -/
def parseLink (line : Bytes) : Option LinkDefinition := do
  if line.head? != some 91#8 then none else
    let i ← linkDelimiter line
    if i + 3 ≥ line.length || !indentsAt line (i + 2) then none else
      let url := Strings.trimSpace (line.drop (i + 3))
      let j ← schemeSeparator url
      if supportedScheme url j then
        some ⟨(line.take i).drop 1, url, false⟩
      else none

theorem parseLink_spec (line : Bytes) (result : LinkDefinition) :
    parseLink line = some result ↔
      line.head? = some 91#8 ∧ ∃ i j,
        linkDelimiter line = some i ∧ i + 3 < line.length ∧ indentsAt line (i + 2) = true ∧
        let url := Strings.trimSpace (line.drop (i + 3))
        schemeSeparator url = some j ∧ supportedScheme url j = true ∧
        (⟨(line.take i).drop 1, url, false⟩ : LinkDefinition) = result := by
  by_cases openBracket : line.head? = some 91#8
  · cases delim : linkDelimiter line with
    | none => simp [parseLink, openBracket, delim]
    | some i =>
      by_cases position : i + 3 < line.length
      · by_cases space : indentsAt line (i + 2) = true
        · cases colon : schemeSeparator (Strings.trimSpace (line.drop (i + 3))) with
          | none => simp [parseLink, openBracket, delim, Nat.not_le.mpr position, space, colon]
          | some j =>
            by_cases scheme : supportedScheme (Strings.trimSpace (line.drop (i + 3))) j = true
            · simp [parseLink, openBracket, delim, Nat.not_le.mpr position, space, colon, scheme, position]
            · simp [parseLink, openBracket, delim, Nat.not_le.mpr position, space, colon, scheme, position]
        · simp [parseLink, openBracket, delim, space]
      · simp [parseLink, openBracket, delim, Nat.le_of_not_gt position, position]
  · simp [parseLink, openBracket]

structure LinkRef where
  id : Nat
  value : LinkDefinition

abbrev LinkMap := List (Bytes × Option LinkRef)

structure ParagraphState where
  definitions : Option (List LinkRef)
  lookup : Option LinkMap
  nextId : Nat

inductive ParagraphOutcome where
  | plain (body : Bytes)
  | linkDefinitions
  | panic

def linkEntry (entries : LinkMap) (text : Bytes) : Option LinkRef :=
  ((entries.find? (fun entry => entry.1 == text)).map Prod.snd).join

private def insertFirst (entries : LinkMap) (ref : LinkRef) : LinkMap :=
  if (linkEntry entries ref.value.text).isSome then entries
  else (ref.value.text, some ref) :: entries.filter (fun entry => entry.1 != ref.value.text)

private def collectDefinitions : List Bytes → Option (List LinkDefinition)
  | [] => some []
  | line :: rest => do
    let link ← parseLink line
    let links ← collectDefinitions rest
    return link :: links

private def joinLines (lines : List Bytes) : Bytes :=
  (List.intersperse [10] lines).flatten

/-- Each new ordinal models a fresh pointer, shared between the appended
    definition and its map entry when this definition wins. -/
private def addDefinitions : Option ParagraphState → List LinkDefinition →
    ParagraphOutcome × Option ParagraphState
  | state, [] => (.linkDefinitions, state)
  | none, _ :: _ => (.panic, none)
  | some state, link :: rest =>
    match state.definitions with
    | none => (.panic, some state)
    | some definitions =>
      let ref := ⟨state.nextId, link⟩
      let next := { state with definitions := some (definitions ++ [ref]), nextId := state.nextId + 1 }
      match state.lookup with
      | none => (.panic, some next)
      | some table =>
        addDefinitions (some { next with lookup := some (insertFirst table ref) }) rest

/-- Go 1.27.0, src/go/doc/comment/parse.go:644–664. Parse the entire
    list before changing parser state. A normal paragraph has a single
    Plain node. The state returned with panic retains any earlier append. -/
def paragraph (state : Option ParagraphState) (lines : List Bytes) :
    ParagraphOutcome × Option ParagraphState :=
  match collectDefinitions lines with
  | none => (.plain (joinLines lines), state)
  | some links => addDefinitions state links

private theorem collectDefinitions_failure (lines : List Bytes) :
    collectDefinitions lines = none ↔ ∃ line ∈ lines, parseLink line = none := by
  induction lines with
  | nil => simp [collectDefinitions]
  | cons line rest ih =>
    cases result : parseLink line <;> cases tail : collectDefinitions rest <;>
      simp_all [collectDefinitions, List.mem_cons]

theorem paragraph_fallback (state : Option ParagraphState) (lines : List Bytes)
    (invalid : ∃ line ∈ lines, parseLink line = none) :
    paragraph state lines = (.plain (joinLines lines), state) := by
  simp [paragraph, (collectDefinitions_failure lines).mpr invalid]

theorem paragraph_empty (state : Option ParagraphState) :
    paragraph state [] = (.linkDefinitions, state) := rfl

theorem paragraph_nilReceiver (line : Bytes) (lines : List Bytes) (definitions : List LinkDefinition)
    (parsed : collectDefinitions (line :: lines) = some definitions) :
    paragraph none (line :: lines) = (.panic, none) := by
  cases link : parseLink line <;> cases rest : collectDefinitions lines <;>
    simp_all [collectDefinitions, paragraph]
  subst definitions
  rfl

theorem paragraph_nilMap (state : ParagraphState) (lines : List Bytes)
    (link : LinkDefinition) (rest : List LinkDefinition) (before : List LinkRef)
    (parsed : collectDefinitions lines = some (link :: rest))
    (doc : state.definitions = some before) (noMap : state.lookup = none) :
    paragraph (some state) lines =
      (.panic, some { state with
        definitions := some (before ++ [⟨state.nextId, link⟩])
        nextId := state.nextId + 1 }) := by
  simp [paragraph, parsed, addDefinitions, doc, noMap]

private def newRefs (nextId : Nat) : List LinkDefinition → List LinkRef
  | [] => []
  | defn :: rest => ⟨nextId, defn⟩ :: newRefs (nextId + 1) rest

private theorem addDefinitions_success (state : ParagraphState) (links : List LinkDefinition)
    (before : List LinkRef) (table : LinkMap)
    (doc : state.definitions = some before) (present : state.lookup = some table) :
    addDefinitions (some state) links =
      (.linkDefinitions, some { state with
        definitions := some (before ++ newRefs state.nextId links)
        lookup := some ((newRefs state.nextId links).foldl insertFirst table)
        nextId := state.nextId + links.length }) := by
  induction links generalizing state before table with
  | nil =>
    cases state
    simp_all [addDefinitions, newRefs]
  | cons link rest ih =>
    simp only [addDefinitions, doc, present, newRefs, List.foldl_cons]
    rw [ih _ _ _ rfl rfl]
    simp [List.append_assoc, Nat.add_assoc]
    omega

theorem paragraph_success (state : ParagraphState) (lines : List Bytes)
    (links : List LinkDefinition) (before : List LinkRef) (table : LinkMap)
    (parsed : collectDefinitions lines = some links)
    (doc : state.definitions = some before) (present : state.lookup = some table) :
    paragraph (some state) lines =
      (.linkDefinitions, some { state with
        definitions := some (before ++ newRefs state.nextId links)
        lookup := some ((newRefs state.nextId links).foldl insertFirst table)
        nextId := state.nextId + links.length }) := by
  rw [paragraph, parsed]
  exact addDefinitions_success state links before table doc present

private theorem linkEntry_first (ref : LinkRef) (table : LinkMap) (text : Bytes) :
    linkEntry (insertFirst table ref) text =
      if text = ref.value.text ∧ linkEntry table text = none
      then some ref else linkEntry table text := by
  by_cases same : text = ref.value.text
  · subst text
    cases found : linkEntry table ref.value.text with
    | none =>
      simp only [insertFirst, found, Option.isSome_none, Bool.false_eq_true, ite_false, and_self, ite_true]
      simp [linkEntry]
    | some old =>
      simp [insertFirst, found]
  · have unchanged : (table.filter (fun entry => entry.1 != ref.value.text)).find?
        (fun entry => entry.1 == text) = table.find? (fun entry => entry.1 == text) := by
      induction table with
      | nil => rfl
      | cons entry rest ih =>
        by_cases hit : entry.1 = text
        · simp [hit, same]
        · have diff : ref.value.text ≠ text := Ne.symm same
          by_cases removed : entry.1 = ref.value.text <;> simp [removed, hit, diff, ih]
    by_cases existing : (linkEntry table ref.value.text).isSome
    · simp [insertFirst, existing, same]
    · have diff : ref.value.text ≠ text := Ne.symm same
      simp only [insertFirst, existing, ite_false, same, false_and]
      simp [linkEntry, diff, unchanged]

private theorem lookupFirstBatch (refs : List LinkRef) (table : LinkMap) (text : Bytes) :
    linkEntry (refs.foldl insertFirst table) text =
      (linkEntry table text).or (refs.find? (fun ref => ref.value.text == text)) := by
  induction refs generalizing table with
  | nil => cases found : linkEntry table text <;> simp [found]
  | cons ref rest ih =>
    rw [List.foldl_cons, ih, linkEntry_first]
    cases found : linkEntry table text <;>
      by_cases same : text = ref.value.text <;>
      simp [same, Ne.symm]

theorem paragraph_firstDefinition (state : ParagraphState) (lines : List Bytes)
    (links : List LinkDefinition) (before : List LinkRef) (table : LinkMap) (text : Bytes)
    (parsed : collectDefinitions lines = some links)
    (doc : state.definitions = some before) (present : state.lookup = some table) :
    ((paragraph (some state) lines).2.bind ParagraphState.lookup).bind
      (fun entries => linkEntry entries text) =
      (linkEntry table text).or ((newRefs state.nextId links).find? (fun ref => ref.value.text == text)) := by
  rw [paragraph_success state lines links before table parsed doc present]
  exact lookupFirstBatch (newRefs state.nextId links) table text

theorem paragraph_nilDoc (state : ParagraphState) (lines : List Bytes)
    (link : LinkDefinition) (rest : List LinkDefinition)
    (parsed : collectDefinitions lines = some (link :: rest)) (noDoc : state.definitions = none) :
    paragraph (some state) lines = (.panic, some state) := by
  simp [paragraph, parsed, addDefinitions, noDoc]

end GoLean.Go.Doc.Comment
