import GoLean.Go.Doc.Comment.AutoURL
import GoLean.Go.Doc.Comment.Identifier

namespace GoLean.Go.Doc.Comment

private abbrev Bytes := List (BitVec 8)

inductive ParsedText where
  | plain (body : Bytes)
  | italic (body : Bytes)
  | link (body : Bytes) (url : Bytes) (italic : Bool)

private inductive TextPiece where
  | plain (body : Bytes)
  | node (text : ParsedText)

abbrev ParseTextWords := List (Bytes × Bytes)

private def quotePiece (input : Bytes) (index : Nat) : Nat × TextPiece :=
  if input.take 2 == [96#8, 96#8] then
    if input[2]? == some 96#8 then
      -- The pinned backtick loop uses the absolute index into its suffix.
      let count := 3 + ((input.drop (index + 3)).takeWhile (· == 96#8)).length
      (count, .plain (input.take count))
    else (2, .plain [226, 128, 156])
  else if input.take 2 == [39#8, 39#8] then (2, .plain [226, 128, 157])
  else (1, .plain (input.take 1))

private def textPiece (words : Option ParseTextWords) (autoLink : Bool)
    (input : Bytes) (index : Nat) : Except Unit (Nat × TextPiece) := do
  if autoLink then
    if let some url := autoURL input then
      return (url.length, .node (.link url url false))
    let (name, found) := ident input
    if found then
      let some words := words | throw ()
      let url := ((words.find? fun entry => entry.1 == name).map Prod.snd)
      return (name.length, match url with
        | none => .plain name
        | some [] => .node (.italic name)
        | some target => .node (.link name target true))
  return quotePiece input index

private def scanPieces (words : Option ParseTextWords) (autoLink : Bool) :
    Nat → Nat → Bytes → Except Unit (List TextPiece)
  | 0, _, _ => .ok []
  | _, _, [] => .ok []
  | fuel + 1, index, input => do
    let (count, piece) ← textPiece words autoLink input index
    let rest ← scanPieces words autoLink fuel (index + count) (input.drop count)
    return piece :: rest

private def flushPlain (out : List ParsedText) (pending : Bytes) : List ParsedText :=
  if pending.isEmpty then out else out ++ [.plain pending]

private def appendPieces : List TextPiece → List ParsedText → Bytes → List ParsedText
  | [], out, pending => flushPlain out pending
  | .plain bytes :: rest, out, pending => appendPieces rest out (pending ++ bytes)
  | .node node :: rest, out, pending =>
    appendPieces rest (flushPlain out pending ++ [node]) []

/-- Go 1.27.0, src/go/doc/comment/parse.go:896–970. None for the
    word map represents a nil receiver or embedded parser. The existing
    output nodes are an opaque prefix and are not coalesced with new text.
    None for output means a nil slice. -/
def parseText (words : Option ParseTextWords) (out : Option (List ParsedText))
    (input : Bytes) (autoLink : Bool) : Except Unit (Option (List ParsedText)) := do
  let pieces ← scanPieces words autoLink input.length 0 input
  let appended := appendPieces pieces [] []
  return if appended.isEmpty then out else some (out.getD [] ++ appended)

private def packPieces : List TextPiece → Bytes × List ParsedText
  | [] => ([], [])
  | .plain body :: rest =>
    let (leading, nodes) := packPieces rest
    (body ++ leading, nodes)
  | .node node :: rest =>
    let (leading, nodes) := packPieces rest
    ([], node :: (if leading.isEmpty then nodes else .plain leading :: nodes))

private theorem appendPieces_spec (pieces : List TextPiece) (out : List ParsedText) (pending : Bytes) :
    appendPieces pieces out pending =
      let (leading, nodes) := packPieces pieces
      let merged := pending ++ leading
      out ++ (if merged.isEmpty then nodes else .plain merged :: nodes) := by
  induction pieces generalizing out pending with
  | nil => cases pending <;> simp [appendPieces, flushPlain, packPieces]
  | cons piece rest ih =>
    cases piece with
    | plain body =>
      simp only [appendPieces, packPieces, ih, List.append_assoc]
      rfl
    | node node =>
      simp only [appendPieces, packPieces, ih, List.nil_append, List.append_nil]
      cases pending <;> simp [flushPlain, List.append_assoc]

/-- Every uninterrupted run of plain pieces becomes one nonempty plain
    node, and existing output stays intact as a prefix. A tokenization
    panic is propagated and produces no returned slice. -/
theorem parseText_spec (words : Option ParseTextWords) (out : Option (List ParsedText))
    (input : Bytes) (autoLink : Bool) :
    parseText words out input autoLink =
      (scanPieces words autoLink input.length 0 input).map (fun pieces =>
        let (leading, nodes) := packPieces pieces
        let result := if leading.isEmpty then nodes else .plain leading :: nodes
        match result with
        | [] => out
        | _ :: _ => some (out.getD [] ++ result)) := by
  cases h : scanPieces words autoLink input.length 0 input with
  | error problem => simp only [parseText, h]; rfl
  | ok pieces =>
    simp only [parseText, h, appendPieces_spec, List.nil_append]
    dsimp only [bind, pure, Except.bind, Except.map]
    generalize (if (packPieces pieces).1.isEmpty then (packPieces pieces).2
      else .plain (packPieces pieces).1 :: (packPieces pieces).2) = result
    cases result <;> rfl

theorem parseText_empty (words : Option ParseTextWords) (out : Option (List ParsedText))
    (autoLink : Bool) : parseText words out [] autoLink = .ok out := rfl

/-- The non-link step specifies curly quote substitutions and the pinned
    triple-backtick rule, whose lookahead uses the absolute source cursor
    even though the input is already the suffix at that cursor. -/
private def punctuationToken (input : Bytes) (cursor : Nat) : Nat × TextPiece :=
  if input.take 3 = [96, 96, 96] then
    let width := 3 + ((input.drop (cursor + 3)).takeWhile (· == 96#8)).length
    (width, .plain (input.take width))
  else if input.take 2 = [96, 96] then (2, .plain [226, 128, 156])
  else if input.take 2 = [39, 39] then (2, .plain [226, 128, 157])
  else (1, .plain (input.take 1))

private theorem quotePiece_spec (input : Bytes) (cursor : Nat) :
    quotePiece input cursor = punctuationToken input cursor := by
  have triple : input.take 3 = [96, 96, 96] ↔
      input.take 2 = [96, 96] ∧ input[2]? = some 96 := by
    match input with
    | [] | [_] | [_, _] | _ :: _ :: _ :: _ => simp [List.take, and_assoc]
  simp only [quotePiece, punctuationToken, triple, beq_iff_eq]
  split <;> split <;> simp_all

private def wordToken (dictionary : ParseTextWords) (name : Bytes) : Nat × TextPiece :=
  let word := (dictionary.find? (fun entry => entry.1 == name)).map Prod.snd
  (name.length, match word with
    | none => .plain name
    | some [] => .node (.italic name)
    | some target => .node (.link name target true))

/-- The tokenizer uses the URL branch before the identifier branch, so
    neither a competing word entry nor an absent word map alters a URL. -/
private def tokenRule (words : Option ParseTextWords) (autoLink : Bool)
    (input : Bytes) (cursor : Nat) : Except Unit (Nat × TextPiece) :=
  if !autoLink then .ok (punctuationToken input cursor)
  else
    match autoURL input with
    | some url => .ok (url.length, .node (.link url url false))
    | none =>
      let (name, found) := ident input
      if found then
        match words with
        | none => .error ()
        | some dictionary => .ok (wordToken dictionary name)
      else .ok (punctuationToken input cursor)

private theorem textPiece_rule (words : Option ParseTextWords) (autoLink : Bool)
    (input : Bytes) (cursor : Nat) :
    textPiece words autoLink input cursor = tokenRule words autoLink input cursor := by
  cases autoLink
  · simp [textPiece, tokenRule, quotePiece_spec]; rfl
  · cases h : autoURL input with
    | some url => simp [textPiece, tokenRule, h]; rfl
    | none =>
      rcases lookup : ident input with ⟨name, found⟩
      cases found <;> cases words <;>
        simp [textPiece, tokenRule, h, lookup, quotePiece_spec, wordToken] <;> rfl

private def scanByRule (words : Option ParseTextWords) (autoLink : Bool) :
    Nat → Nat → Bytes → Except Unit (List TextPiece)
  | 0, _, _ | _, _, [] => .ok []
  | fuel + 1, cursor, input => do
    let (width, piece) ← tokenRule words autoLink input cursor
    let tail ← scanByRule words autoLink fuel (cursor + width) (input.drop width)
    return piece :: tail

private theorem scanPieces_rule (words : Option ParseTextWords) (autoLink : Bool)
    (fuel cursor : Nat) (input : Bytes) :
    scanPieces words autoLink fuel cursor input = scanByRule words autoLink fuel cursor input := by
  induction fuel generalizing cursor input with
  | zero => rfl
  | succ fuel ih =>
    cases input with
    | nil => rfl
    | cons byte tail =>
      simp only [scanPieces, scanByRule, textPiece_rule, ih]

/-- Every scanner step, including steps after a prefix has moved the cursor,
    follows the URL-first tokenizer and explicit punctuation rules above. -/
theorem parseText_tokens (words : Option ParseTextWords) (out : Option (List ParsedText))
    (input : Bytes) (autoLink : Bool) :
    parseText words out input autoLink =
      (scanByRule words autoLink input.length 0 input).map (fun pieces =>
        let (leading, nodes) := packPieces pieces
        let result := if leading.isEmpty then nodes else .plain leading :: nodes
        match result with
        | [] => out
        | _ :: _ => some (out.getD [] ++ result)) := by
  rw [parseText_spec, scanPieces_rule]

end GoLean.Go.Doc.Comment
