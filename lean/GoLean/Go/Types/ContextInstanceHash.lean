import GoLean.Go.Types.ContextGetID

namespace GoLean.Go.Types.ContextInstanceHash

open GoLean.Go.Types.ContextGetID (Context getID)

inductive Part where
  | literal (text : String)
  | reference (key : Nat)

abbrev Descriptor := List Part

structure Origin where
  key : Nat
  descriptor : Descriptor

def render (context : Context) : Descriptor → Context × String
  | [] => (context, "")
  | .literal text :: tail =>
    let (result, suffix) := render context tail
    (result, text ++ suffix)
  | .reference key :: tail =>
    let (id, updated) := getID context key
    let (result, suffix) := render updated tail
    (result, toString id ++ suffix)

def joinArgs (context : Context) : List Descriptor → Context × String
  | [] => (context, "")
  | first :: rest =>
    let (updated, head) := render context first
    let (result, tail) := joinArgs updated rest
    (result, head ++ if rest.isEmpty then "" else "," ++ tail)

def normalize (raw : String) : String :=
  String.ofList (raw.toList.map fun c => if c == ' ' then '#' else c)

/-- Go 1.27.0, go/types/context.go:68–87. Reserve the origin ID,
then write the origin and arguments in order. Separate projected
descriptor literals from nested identity writes so the model retains
per-context allocation even at named types below the origin. -/
def instanceHash (context : Option Context) (origin : Option Origin)
    (args : List Descriptor) : Except String (Context × String) :=
  match context with
  | none => .error "context"
  | some state =>
    match origin with
    | none => .error "origin"
    | some root =>
      let (id, updated) := getID state root.key
      let (afterOrigin, renderedOrigin) := render updated root.descriptor
      let (result, argumentText) := joinArgs afterOrigin args
      let suffix := if args.isEmpty then "" else "[" ++ argumentText ++ "]"
      .ok (result, normalize (toString id ++ renderedOrigin ++ suffix))

theorem absent_context (origin : Option Origin) (args : List Descriptor) :
    instanceHash none origin args = .error "context" := rfl

theorem absent_origin (context : Context) (args : List Descriptor) :
    instanceHash (some context) none args = .error "origin" := rfl

theorem no_args (context : Context) (origin : Origin) :
    let (id, updated) := getID context origin.key
    let (result, contents) := render updated origin.descriptor
    instanceHash (some context) (some origin) [] = .ok (result, normalize (toString id ++ contents)) := by
  simp [instanceHash, joinArgs]

/-- The order specification keeps each rendered argument separate
until the final intercalation. -/
def renderArgs (context : Context) : List Descriptor → Context × List String
  | [] => (context, [])
  | first :: rest =>
    let (updated, head) := render context first
    let (result, tail) := renderArgs updated rest
    (result, head :: tail)

private theorem joinArgs_intercalates (context : Context) (args : List Descriptor) :
    joinArgs context args = ((renderArgs context args).1, ",".intercalate (renderArgs context args).2) := by
  induction args generalizing context with
  | nil => simp [joinArgs, renderArgs]
  | cons first rest ih =>
    cases rest with
    | nil => simp [joinArgs, renderArgs]
    | cons next tail =>
      simp only [joinArgs.eq_2, ih, List.isEmpty_cons, renderArgs.eq_2]
      simp [String.intercalate_cons_cons, String.append_assoc]

theorem args_in_order (context : Context) (origin : Origin) (first : Descriptor) (rest : List Descriptor) :
    let (id, updated) := getID context origin.key
    let (afterOrigin, contents) := render updated origin.descriptor
    let (result, argumentTexts) := renderArgs afterOrigin (first :: rest)
    instanceHash (some context) (some origin) (first :: rest) =
      .ok (result, normalize (toString id ++ contents ++ "[" ++ ",".intercalate argumentTexts ++ "]")) := by
  simp [instanceHash, joinArgs_intercalates, String.append_assoc]

theorem named_origin_allocated_first (context : Context) (key : Nat) (text : String) :
    let (id, updated) := getID context key
    instanceHash (some context) (some ⟨key, [.reference key, .literal text]⟩) [] =
      .ok (updated, normalize (toString id ++ toString id ++ text)) := by
  cases equation : getID context key with
  | mk id updated =>
    have reused := GoLean.Go.Types.ContextGetID.repeated_key context key
    simp [equation] at reused
    simp [instanceHash, render, joinArgs, equation, reused, String.append_assoc]

theorem hash_has_no_space (context : Option Context) (origin : Option Origin)
    (args : List Descriptor) (result : Context) (hash : String)
    (ok : instanceHash context origin args = .ok (result, hash)) :
    ' ' ∉ hash.toList := by
  cases context <;> cases origin <;> simp [instanceHash] at ok
  rcases ok with ⟨_, rfl⟩
  simp only [normalize, String.toList_ofList, List.mem_map]
  rintro ⟨c, _, equal⟩
  split at equal <;> simp_all

/-- A reference hit preserves the entire context; a miss changes only
the requested key and advances the next available ID. -/
def referenceSpec (context : Context) (key : Nat) : Nat × Context :=
  match context.ids key with
  | some id => (id, context)
  | none => (context.nextID,
    ⟨fun other => if other = key then some context.nextID else context.ids other,
      context.nextID + 1⟩)

private theorem getID_spec (context : Context) (key : Nat) :
    getID context key = referenceSpec context key := by
  cases h : context.ids key with
  | some id => simp [referenceSpec, h, getID]
  | none => simp [referenceSpec, getID, h]

/-- Collect the emitted fragments and the resulting context. Keeping
fragments separate from concatenation makes both writing and state explicit. -/
def renderFragments (context : Context) : Descriptor → Context × List String
  | [] => (context, [])
  | .literal text :: tail =>
    let (result, fragments) := renderFragments context tail
    (result, text :: fragments)
  | .reference key :: tail =>
    let (id, updated) := referenceSpec context key
    let (result, fragments) := renderFragments updated tail
    (result, toString id :: fragments)

private theorem render_fragments (context : Context) (descriptor : Descriptor) :
    render context descriptor =
      ((renderFragments context descriptor).1, String.join (renderFragments context descriptor).2) := by
  induction descriptor generalizing context with
  | nil => rfl
  | cons part tail ih =>
    cases part <;> simp [render, renderFragments, ih, getID_spec, String.join_cons]

def argumentFragments (context : Context) : List Descriptor → Context × List String
  | [] => (context, [])
  | first :: rest =>
    let (updated, head) := renderFragments context first
    let (result, tail) := argumentFragments updated rest
    (result, String.join head :: tail)

private theorem renderArgs_fragments (context : Context) (args : List Descriptor) :
    renderArgs context args = argumentFragments context args := by
  induction args generalizing context with
  | nil => rfl
  | cons first rest ih =>
    simp [renderArgs, argumentFragments, render_fragments, ih]

/-- Replace U+0020 with U+0023, leaving every other character unchanged. -/
def normalizedChars : List Char → List Char
  | [] => []
  | ' ' :: rest => '#' :: normalizedChars rest
  | c :: rest => c :: normalizedChars rest

private theorem normalize_chars (raw : String) :
    normalize raw = String.ofList (normalizedChars raw.toList) := by
  unfold normalize
  congr 1
  generalize raw.toList = chars
  simp only [beq_iff_eq]
  induction chars with
  | nil => rfl
  | cons c rest ih =>
    by_cases h : c = ' '
    · subst c
      simp [normalizedChars, ih]
    · simp [normalizedChars, h, ih]

theorem instanceHash_exact (context : Context) (origin : Origin) (args : List Descriptor) :
    let (id, withOriginID) := referenceSpec context origin.key
    let (afterOrigin, originParts) := renderFragments withOriginID origin.descriptor
    let (result, arguments) := argumentFragments afterOrigin args
    let suffix := if args.isEmpty then "" else "[" ++ ",".intercalate arguments ++ "]"
    let raw := toString id ++ String.join originParts ++ suffix
    instanceHash (some context) (some origin) args =
      .ok (result, String.ofList (normalizedChars raw.toList)) := by
  simp [instanceHash, getID_spec, render_fragments, joinArgs_intercalates,
    renderArgs_fragments, normalize_chars]

end GoLean.Go.Types.ContextInstanceHash
