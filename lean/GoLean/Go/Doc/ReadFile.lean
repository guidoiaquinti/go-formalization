import GoLean.Go.Doc.AssumedPackageName
import GoLean.Go.Doc.ReadDoc

namespace GoLean.Go.Doc

abbrev ReadFileBytes := List (BitVec 8)

structure FileImport where
  decoded : Option ReadFileBytes
  explicitName : ReadFileBytes

inductive FileDecl where
  | imports (specs : List FileImport)
  | value (declaration : Nat)
  | types (declaration : Nat) (parenthesized : Bool) (specs : List (Option Nat))
  | ignored

inductive FileReadCall where
  | doc
  | values (declaration : Nat)
  | originalType (declaration spec : Nat)
  | syntheticType (sourceDeclaration spec : Nat)
  | notes
  deriving DecidableEq

structure ReadFileState where
  doc : List Nat
  imports : List (ReadFileBytes × Nat)
  importByName : List (ReadFileBytes × ReadFileBytes)
  hasDotImp : Bool
  calls : List FileReadCall

structure ReadFileResult where
  reader : ReadFileState
  docPresent : Bool
  commentsPresent : Bool

private def putEntry (name : ReadFileBytes) (value : α)
    (entries : List (ReadFileBytes × α)) : List (ReadFileBytes × α) :=
  (name, value) :: entries.filter (fun entry => entry.1 != name)

def importBinding (name : ReadFileBytes) (entries : List (ReadFileBytes × ReadFileBytes)) :
    Option ReadFileBytes :=
  (entries.find? (fun entry => entry.1 == name)).map Prod.snd

private def addFileImport (width : Nat) (state : ReadFileState) (spec : FileImport) : ReadFileState :=
  match spec.decoded with
  | none => state
  | some path =>
    let state := {state with imports := putEntry path 1 state.imports}
    if spec.explicitName = [46] then {state with hasDotImp := true}
    else
      let name := if spec.explicitName.isEmpty then assumedPackageName width path else spec.explicitName
      match importBinding name state.importByName with
      | none => {state with importByName := putEntry name path state.importByName}
      | some old =>
        if old != path && !old.isEmpty then
          {state with importByName := putEntry name [] state.importByName}
        else state

private def readFileDecl (width : Nat) (state : ReadFileState) (decl : FileDecl) : ReadFileState :=
  match decl with
  | .ignored => state
  | .imports specs => specs.foldl (addFileImport width) state
  | .value id => {state with calls := state.calls ++ [.values id]}
  | .types id parenthesized specs =>
    let calls := match specs, parenthesized with
      | [spec], false => spec.toList.map (FileReadCall.originalType id)
      | _, _ => specs.filterMap (Option.map (FileReadCall.syntheticType id))
    {state with calls := state.calls ++ calls}

/-- Go 1.27.0, src/go/doc/reader.go:562–648. Import specs carry their
projected unquote outcomes. Type calls identify the source declaration
and spec, with synthetic token positions taken from the spec. The value,
type, and note delegates are represented by their ordered calls. -/
def readFile (width : Nat) (state : ReadFileState) (doc : Option (List Nat)) (commentsPresent preserve : Bool)
    (decls : List FileDecl) : ReadFileResult :=
  let started := match doc with
    | none => state
    | some text => {state with doc := (readDoc (some state.doc) (.ok text)).toOption.getD [],
                               calls := state.calls ++ [.doc]}
  let parsed := decls.foldl (readFileDecl width) started
  ⟨{parsed with calls := parsed.calls ++ [.notes]}, preserve && doc.isSome,
    preserve && commentsPresent⟩

private def declarationCalls : FileDecl → List FileReadCall
  | .value declaration => [.values declaration]
  | .types declaration false [spec] => spec.toList.map (FileReadCall.originalType declaration)
  | .types declaration _ specs => specs.filterMap (Option.map (FileReadCall.syntheticType declaration))
  | _ => []

private theorem importCalls (width : Nat) (state : ReadFileState) (spec : FileImport) :
    (addFileImport width state spec).calls = state.calls := by
  cases spec with
  | mk decoded name =>
    cases decoded with
    | none => rfl
    | some path =>
      simp only [addFileImport]
      split
      · rfl
      · split
        · rfl
        · split <;> rfl

private theorem importFoldCalls (width : Nat) (state : ReadFileState) (specs : List FileImport) :
    (specs.foldl (addFileImport width) state).calls = state.calls := by
  induction specs generalizing state with
  | nil => rfl
  | cons spec rest ih => simp [ih, importCalls]

private theorem declarationCallOrder (width : Nat) (state : ReadFileState) (decl : FileDecl) :
    (readFileDecl width state decl).calls = state.calls ++ declarationCalls decl := by
  cases decl with
  | imports specs => simp [readFileDecl, declarationCalls, importFoldCalls]
  | value | ignored => simp [readFileDecl, declarationCalls]
  | types id par specs =>
    cases specs with
    | nil => cases par <;> rfl
    | cons first tail =>
      cases tail <;> cases par <;> rfl

private theorem declarationFoldCallOrder (width : Nat) (state : ReadFileState) (decls : List FileDecl) :
    (decls.foldl (readFileDecl width) state).calls = state.calls ++ decls.flatMap declarationCalls := by
  induction decls generalizing state with
  | nil => simp
  | cons head rest ih => simp [ih, declarationCallOrder, List.append_assoc]

theorem readFile_callOrder (width : Nat) (state : ReadFileState) (doc : Option (List Nat))
    (commentsPresent preserve : Bool) (decls : List FileDecl) :
    (readFile width state doc commentsPresent preserve decls).reader.calls =
      state.calls ++ (if doc.isSome then [.doc] else []) ++ decls.flatMap declarationCalls ++ [.notes] := by
  cases doc <;> simp [readFile, declarationFoldCallOrder]

theorem readFile_preserve (width : Nat) (state : ReadFileState) (doc : Option (List Nat))
    (commentsPresent preserve : Bool) (decls : List FileDecl) :
    let result := readFile width state doc commentsPresent preserve decls
    result.docPresent = (preserve && doc.isSome) ∧
    result.commentsPresent = (preserve && commentsPresent) := ⟨rfl, rfl⟩

private theorem importBinding_put (name path : ReadFileBytes) (entries : List (ReadFileBytes × ReadFileBytes)) :
    importBinding name (putEntry name path entries) = some path := by
  simp [importBinding, putEntry]

theorem readFile_namedImport (width : Nat) (state : ReadFileState) (name path : ReadFileBytes)
    (notDot : name ≠ [46]) (nonempty : name ≠ []) :
    let result := (readFile width state none false false [.imports [⟨some path, name⟩]]).reader
    result.hasDotImp = state.hasDotImp ∧
    result.imports = putEntry path 1 state.imports ∧
    importBinding name result.importByName =
      match importBinding name state.importByName with
      | none => some path
      | some old => if old = path then some path else some [] := by
  simp only [readFile, List.foldl_cons, List.foldl_nil, readFileDecl, addFileImport,
    ite_eq_right notDot, List.isEmpty_iff, nonempty, ite_false]
  split <;> rename_i outcome
  · simp [importBinding_put]
  · rename_i old
    by_cases same : old = path
    · simp [same, outcome]
    · by_cases ambiguous : old = []
      · simp [ambiguous, outcome]
      · simp [ambiguous, same, importBinding_put]

theorem readFile_dotImport (width : Nat) (state : ReadFileState) (path : ReadFileBytes) :
    let result := (readFile width state none false false [.imports [⟨some path, [46]⟩]]).reader
    result.hasDotImp = true ∧ result.imports = putEntry path 1 state.imports ∧
      result.importByName = state.importByName := by simp [readFile, readFileDecl, addFileImport]

theorem readFile_defaultImport (width : Nat) (state : ReadFileState) (path : ReadFileBytes) :
    let name := assumedPackageName width path
    let result := (readFile width state none false false [.imports [⟨some path, []⟩]]).reader
    result.hasDotImp = state.hasDotImp ∧
    result.imports = putEntry path 1 state.imports ∧
    importBinding name result.importByName =
      match importBinding name state.importByName with
      | none => some path
      | some old => if old = path then some path else some [] := by
  simp only [readFile, List.foldl_cons, List.foldl_nil, readFileDecl, addFileImport,
    ite_eq_right (show ([] : ReadFileBytes) ≠ [46] by decide), List.isEmpty_nil, ite_true]
  split <;> rename_i outcome
  · simp [importBinding_put]
  · rename_i old
    by_cases same : old = path
    · simp [same, outcome]
    · by_cases ambiguous : old = []
      · simp [ambiguous, outcome]
      · simp [ambiguous, same, importBinding_put]

theorem readFile_invalidImport (width : Nat) (state : ReadFileState) (name : ReadFileBytes) :
    (readFile width state none false false [.imports [⟨none, name⟩]]).reader =
      {state with calls := state.calls ++ [.notes]} := rfl

private theorem declarationDoc (width : Nat) (state : ReadFileState) (decl : FileDecl) :
    (readFileDecl width state decl).doc = state.doc := by
  have one (start : ReadFileState) (spec : FileImport) :
      (addFileImport width start spec).doc = start.doc := by
    obtain ⟨decoded, name⟩ := spec
    cases decoded with
    | none => rfl
    | some path =>
      simp only [addFileImport]
      split
      · rfl
      · split
        · rfl
        · split <;> rfl
  cases decl with
  | imports specs =>
    induction specs generalizing state with
    | nil => rfl
    | cons hd rest ih =>
      change ((rest.foldl (addFileImport width) (addFileImport width state hd))).doc = state.doc
      change ∀ start : ReadFileState, (rest.foldl (addFileImport width) start).doc = start.doc at ih
      rw [ih]
      exact one state hd
  | _ => rfl

theorem readFile_documentation (width : Nat) (state : ReadFileState) (doc : Option (List Nat))
    (commentsPresent preserve : Bool) (decls : List FileDecl) :
    (readFile width state doc commentsPresent preserve decls).reader.doc =
      match doc with
      | none => state.doc
      | some text => state.doc ++ (if state.doc = [] then [] else [10]) ++ text := by
  have unchanged (start : ReadFileState) (decls : List FileDecl) :
      (decls.foldl (readFileDecl width) start).doc = start.doc := by
    induction decls generalizing start with
    | nil => rfl
    | cons hd rest ih => simp [ih, declarationDoc]
  cases doc <;> simp [readFile, unchanged, readDoc_spec, Except.toOption]

end GoLean.Go.Doc
