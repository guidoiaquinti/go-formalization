import GoLean.Go.Doc.Comment.DocLink
import GoLean.Go.Doc.Comment.ParseText

namespace GoLean.Go.Doc.Comment

inductive LinkedTextNode where
  | text (node : ParsedText)
  | explicitLink (url : DocNameBytes) (label : Option (List ParsedText))
  | documentationLink (target : DocLinkTarget) (label : Option (List ParsedText))

structure LinkedTextDefinition where
  identity : Nat
  url : DocNameBytes

structure LinkedTextParser where
  words : Option ParseTextWords
  lookups : DocLinkLookups
  definitions : List (DocNameBytes × Option LinkedTextDefinition)

structure LinkedTextResult where
  nodes : Except Unit (Option (List LinkedTextNode))
  used : List Nat

private structure BracketCandidate where
  start : Nat
  stop : Nat
  key : DocNameBytes

private def bracketCandidates : DocNameBytes → Nat → Option Nat → DocNameBytes → List BracketCandidate
  | [], _, _, _ => []
  | b :: rest, index, start, buffer =>
    if b == 91#8 then bracketCandidates rest (index + 1) (some index) buffer
    else if b == 93#8 then
      let later := bracketCandidates rest (index + 1) none []
      match start with
      | none => later
      | some atIndex => ⟨atIndex, index, buffer.reverse⟩ :: later
    else
      let normalized := if b == 9#8 || b == 10#8 then 32#8 else b
      bracketCandidates rest (index + 1) start (if start.isSome then normalized :: buffer else buffer)

private inductive LinkedTarget where
  | url (path : DocNameBytes)
  | doc (target : DocLinkTarget)

private def linkedWords (parser : Option LinkedTextParser) : Option ParseTextWords :=
  parser.bind LinkedTextParser.words

private def labelBytes (text : DocNameBytes) (candidate : BracketCandidate) : DocNameBytes :=
  (text.drop (candidate.start + 1)).take (candidate.stop - (candidate.start + 1))

private def resolveLinked (width : Nat) (parser : Option LinkedTextParser) (text : DocNameBytes)
    (candidate : BracketCandidate) (used : List Nat) : Except Unit (Option LinkedTarget) × List Nat :=
  match parser with
  | none => (.error (), used)
  | some parser =>
    match parser.definitions.find? (fun entry => entry.1 == candidate.key) with
    | some (_, none) => (.error (), used)
    | some (_, some defn) =>
      (.ok (some (.url defn.url)),
        if defn.identity ∈ used then used else defn.identity :: used)
    | none =>
      let resolved := docLink width parser.lookups (labelBytes text candidate)
        (text.take candidate.start) (text.drop (candidate.stop + 1))
      (resolved.1.map (Option.map LinkedTarget.doc), used)

private def appendText (out : Option (List LinkedTextNode)) (text : Option (List ParsedText)) :
    Option (List LinkedTextNode) :=
  match text with
  | none | some [] => out
  | some nodes => some (out.getD [] ++ nodes.map LinkedTextNode.text)

private def linkedFlush (parser : Option LinkedTextParser) (text : DocNameBytes)
    (wrote stop : Nat) (out : Option (List LinkedTextNode)) : Except Unit (Option (List LinkedTextNode)) :=
  if wrote < stop then
    (parseText (linkedWords parser) none ((text.drop wrote).take (stop - wrote)) true).map
      (appendText out)
  else .ok out

private def renderCandidates (width : Nat) (parser : Option LinkedTextParser) (text : DocNameBytes) :
    List BracketCandidate → Nat → Option (List LinkedTextNode) → List Nat → LinkedTextResult
  | [], wrote, out, used => ⟨linkedFlush parser text wrote text.length out, used⟩
  | candidate :: rest, wrote, out, used =>
    let (result, used) := resolveLinked width parser text candidate used
    match result with
    | .error () => ⟨.error (), used⟩
    | .ok none => renderCandidates width parser text rest wrote out used
    | .ok (some target) =>
      match linkedFlush parser text wrote candidate.start out with
      | .error () => ⟨.error (), used⟩
      | .ok out =>
        match parseText (linkedWords parser) none (labelBytes text candidate) false with
        | .error () => ⟨.error (), used⟩
        | .ok label =>
          let node := match target with
            | .url url => LinkedTextNode.explicitLink url label
            | .doc target => LinkedTextNode.documentationLink target label
          renderCandidates width parser text rest (candidate.stop + 1)
            (some (out.getD [] ++ [node])) used

/-- Go 1.27.0, src/go/doc/comment/parse.go:784–834. The pure bracket
    prepass keeps the most recent opening index and the accumulated
    normalized lookup bytes. Rendering preserves source order for all
    observable resolution, flush and definition-use operations. -/
def parseLinkedText (width : Nat) (parser : Option LinkedTextParser)
    (text : DocNameBytes) (earlier : List Nat) : LinkedTextResult :=
  renderCandidates width parser text (bracketCandidates text 0 none []) 0 none earlier

theorem parseLinkedText_noBrackets (width : Nat) (parser : Option LinkedTextParser)
    (text : DocNameBytes) (earlier : List Nat)
    (noCandidate : bracketCandidates text 0 none [] = []) :
    parseLinkedText width parser text earlier =
      ⟨(parseText (linkedWords parser) none text true).map (appendText none), earlier⟩ := by
  cases text with
  | nil => rfl
  | cons first rest =>
    have positive : 0 < (first :: rest).length := by simp
    simp only [parseLinkedText, noCandidate, renderCandidates, linkedFlush,
      positive, ite_true, List.drop_zero, Nat.sub_zero, List.take_length]

private theorem resolveUsed (width : Nat) (parser : Option LinkedTextParser) (text : DocNameBytes)
    (candidate : BracketCandidate) (used : List Nat) (id : Nat) (old : id ∈ used) :
    id ∈ (resolveLinked width parser text candidate used).2 := by
  cases parser with
  | none => exact old
  | some parser =>
    cases found : parser.definitions.find? (fun entry => entry.1 == candidate.key) with
    | none => simpa [resolveLinked, found] using old
    | some entry =>
      rcases entry with ⟨key, defn⟩
      cases defn with
      | none => simpa [resolveLinked, found] using old
      | some defn =>
        by_cases present : defn.identity ∈ used <;> simp [resolveLinked, found, present, old]

private theorem renderUsed (width : Nat) (parser : Option LinkedTextParser) (text : DocNameBytes)
    (candidates : List BracketCandidate) (wrote : Nat) (out : Option (List LinkedTextNode))
    (used : List Nat) (id : Nat) (old : id ∈ used) :
    id ∈ (renderCandidates width parser text candidates wrote out used).used := by
  induction candidates generalizing wrote out used with
  | nil => exact old
  | cons candidate rest ih =>
    have keep := resolveUsed width parser text candidate used id old
    simp only [renderCandidates]
    cases obtained : resolveLinked width parser text candidate used with
    | mk result nextUsed =>
      have keep : id ∈ nextUsed := by simpa [obtained] using keep
      cases result with
      | error err => cases err; exact keep
      | ok target =>
        cases target with
        | none => exact ih _ _ _ keep
        | some target =>
          cases flushed : linkedFlush parser text wrote candidate.start out with
          | error err => cases err; exact keep
          | ok next =>
            cases label : parseText (linkedWords parser) none (labelBytes text candidate) false with
            | error err => cases err; exact keep
            | ok nodes => exact ih _ _ _ keep

theorem parseLinkedText_preservesUsed (width : Nat) (parser : Option LinkedTextParser)
    (text : DocNameBytes) (earlier : List Nat) (id : Nat) (used : id ∈ earlier) :
    id ∈ (parseLinkedText width parser text earlier).used :=
  renderUsed width parser text _ 0 none earlier id used

/-- A present definition wins over the doc-link resolver. Mark it, flush
    preceding text, then append the explicit link with autolinking disabled
    in the label. The remaining candidates resume after the closing bracket. -/
theorem parseLinkedText_firstDefinition (width : Nat) (parser : LinkedTextParser)
    (text : DocNameBytes) (earlier : List Nat) (candidate : BracketCandidate)
    (rest : List BracketCandidate) (key : DocNameBytes) (defn : LinkedTextDefinition)
    (first : bracketCandidates text 0 none [] = candidate :: rest)
    (found : parser.definitions.find? (fun entry => entry.1 == candidate.key) = some (key, some defn)) :
    parseLinkedText width (some parser) text earlier =
      let used := if defn.identity ∈ earlier then earlier else defn.identity :: earlier
      match linkedFlush (some parser) text 0 candidate.start none with
      | .error () => ⟨.error (), used⟩
      | .ok out =>
        match parseText parser.words none (labelBytes text candidate) false with
        | .error () => ⟨.error (), used⟩
        | .ok label =>
          renderCandidates width (some parser) text rest (candidate.stop + 1)
            (some (out.getD [] ++ [.explicitLink defn.url label])) used := by
  simp only [parseLinkedText, first, renderCandidates, resolveLinked, found]
  rfl

/-- The selected flag is retained even if either flush or later processing panics. -/
theorem parseLinkedText_marksFirstDefinition (width : Nat) (parser : LinkedTextParser)
    (text : DocNameBytes) (earlier : List Nat) (candidate : BracketCandidate)
    (rest : List BracketCandidate) (key : DocNameBytes) (defn : LinkedTextDefinition)
    (first : bracketCandidates text 0 none [] = candidate :: rest)
    (found : parser.definitions.find? (fun entry => entry.1 == candidate.key) = some (key, some defn)) :
    defn.identity ∈ (parseLinkedText width (some parser) text earlier).used := by
  have marked : defn.identity ∈
      (if defn.identity ∈ earlier then earlier else defn.identity :: earlier) := by
    split <;> simp_all
  rw [parseLinkedText_firstDefinition width parser text earlier candidate rest key defn first found]
  dsimp only
  split
  · exact marked
  · split
    · exact marked
    · exact renderUsed width (some parser) text _ _ _ _ _ marked

private def normalizeDefinitionKey (bytes : DocNameBytes) : DocNameBytes :=
  bytes.map fun b => if b = 9#8 ∨ b = 10#8 then 32#8 else b

private def bracketFree (bytes : DocNameBytes) : Prop :=
  ∀ b ∈ bytes, b ≠ 91#8 ∧ b ≠ 93#8

/-- Scanning a delimiter-free segment advances only the index and, inside
a candidate, adds the normalized segment to the lookup key. -/
private theorem bracketCandidates_segment (segment tail : DocNameBytes) (index : Nat)
    (start : Option Nat) (buffer : DocNameBytes) (free : bracketFree segment) :
    bracketCandidates (segment ++ tail) index start buffer =
      bracketCandidates tail (index + segment.length) start
        (if start.isSome then (normalizeDefinitionKey segment).reverse ++ buffer else buffer) := by
  induction segment generalizing index buffer with
  | nil => simp [normalizeDefinitionKey]
  | cons byte segment ih =>
    have head := free byte (by simp)
    have suffix : bracketFree segment := fun b member => free b (List.mem_cons_of_mem _ member)
    have advance : index + (byte :: segment).length = index + 1 + segment.length := by
      simp only [List.length_cons]
      omega
    rw [advance]
    cases start with
    | none =>
      simpa [bracketCandidates, head.1, head.2] using ih (index + 1) buffer suffix
    | some mostRecent =>
      by_cases norm : byte = 9#8 ∨ byte = 10#8
      · have normalize : (byte == 9#8 || byte == 10#8) = true := by simpa using norm
        simpa [bracketCandidates, head.1, head.2, normalizeDefinitionKey, norm, normalize,
          List.append_assoc] using ih (index + 1) (32#8 :: buffer) suffix
      · have normalize : (byte == 9#8 || byte == 10#8) = false := by simpa using norm
        simpa [bracketCandidates, head.1, head.2, normalizeDefinitionKey, norm, normalize,
          List.append_assoc] using ih (index + 1) (byte :: buffer) suffix

/-- At the first matching close, the lookup key has one space per tab or
line feed, while the candidate indices still point into the unmodified text. -/
theorem parseLinkedText_candidate (width : Nat) (parser : Option LinkedTextParser)
    (before label after : DocNameBytes) (earlier : List Nat)
    (beforeFree : bracketFree before) (labelFree : bracketFree label) :
    let text := before ++ (91#8 :: (label ++ (93#8 :: after)))
    let close := before.length + 1 + label.length
    parseLinkedText width parser text earlier =
      renderCandidates width parser text
        (⟨before.length, close, normalizeDefinitionKey label⟩ ::
          bracketCandidates after (close + 1) none []) 0 none earlier := by
  simp only [parseLinkedText]
  rw [bracketCandidates_segment before _ 0 none [] beforeFree]
  simp only [Nat.zero_add, Option.isSome_none, Bool.false_eq_true, ite_false, bracketCandidates,
    beq_self_eq_true, ite_true]
  rw [bracketCandidates_segment label _ (before.length + 1) (some before.length) [] labelFree]
  simp [bracketCandidates]

/-- A new opening bracket moves the display start without clearing the
lookup bytes accumulated since the previous opening bracket. -/
theorem parseLinkedText_nestedCandidate (width : Nat) (parser : Option LinkedTextParser)
    (before outer inner after : DocNameBytes) (earlier : List Nat)
    (beforeFree : bracketFree before) (outerFree : bracketFree outer)
    (innerFree : bracketFree inner) :
    let text := before ++ (91#8 :: (outer ++ (91#8 :: (inner ++ (93#8 :: after)))))
    let start := before.length + 1 + outer.length
    let close := start + 1 + inner.length
    parseLinkedText width parser text earlier =
      renderCandidates width parser text
        (⟨start, close, normalizeDefinitionKey outer ++ normalizeDefinitionKey inner⟩ ::
          bracketCandidates after (close + 1) none []) 0 none earlier := by
  simp only [parseLinkedText]
  rw [bracketCandidates_segment before _ 0 none [] beforeFree]
  simp only [Nat.zero_add, Option.isSome_none, Bool.false_eq_true, ite_false, bracketCandidates,
    beq_self_eq_true, ite_true]
  rw [bracketCandidates_segment outer _ (before.length + 1) (some before.length) [] outerFree]
  simp only [Option.isSome_some, ite_true, List.append_nil, bracketCandidates, beq_self_eq_true]
  rw [bracketCandidates_segment inner _ (before.length + 1 + outer.length + 1)
    (some (before.length + 1 + outer.length)) (normalizeDefinitionKey outer).reverse innerFree]
  simp [bracketCandidates]

/-- On a definition miss, pass the original (unnormalized) candidate and
its unmodified surrounding bytes to docLink. A hit renders the leading
text in automatic mode, then the original label in nonautomatic mode,
then resumes following the closing bracket. Neither step marks a definition. -/
theorem parseLinkedText_firstDocLink (width : Nat) (parser : LinkedTextParser)
    (text : DocNameBytes) (earlier : List Nat) (candidate : BracketCandidate)
    (rest : List BracketCandidate) (target : DocLinkTarget)
    (first : bracketCandidates text 0 none [] = candidate :: rest)
    (missing : parser.definitions.find? (fun entry => entry.1 == candidate.key) = none)
    (resolved : (docLink width parser.lookups
      ((text.drop (candidate.start + 1)).take (candidate.stop - (candidate.start + 1)))
      (text.take candidate.start) (text.drop (candidate.stop + 1))).1 = .ok (some target)) :
    parseLinkedText width (some parser) text earlier =
      let leading := if candidate.start = 0 then .ok none else
        (parseText parser.words none (text.take candidate.start) true).map (appendText none)
      match leading with
      | .error () => ⟨.error (), earlier⟩
      | .ok out =>
        match parseText parser.words none
          ((text.drop (candidate.start + 1)).take (candidate.stop - (candidate.start + 1))) false with
        | .error () => ⟨.error (), earlier⟩
        | .ok label =>
          renderCandidates width (some parser) text rest (candidate.stop + 1)
            (some (out.getD [] ++ [.documentationLink target label])) earlier := by
  simp only [parseLinkedText, first, renderCandidates, resolveLinked, missing, labelBytes, resolved]
  by_cases start : candidate.start = 0
  · simp [linkedFlush, start, linkedWords, Except.map]
  · have positive : 0 < candidate.start := Nat.pos_of_ne_zero start
    simp [linkedFlush, start, positive, linkedWords, Except.map]

end GoLean.Go.Doc.Comment
