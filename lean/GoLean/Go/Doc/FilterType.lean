namespace GoLean.Go.Doc

mutual
  inductive FilterTypeExpr where
    | ignored
    | invalid
    | paren (child : FilterTypeExpr)
    | star (child : FilterTypeExpr)
    | unary (tilde : Bool) (child : FilterTypeExpr)
    | binary (union : Bool) (left right : FilterTypeExpr)
    | array (element : FilterTypeExpr)
    | structureType (identity : Nat)
    | interfaceType (identity : Nat)
    | function (typeParams params results : FilterTypeParameters)
    | map (key value : FilterTypeExpr)
    | channel (value : FilterTypeExpr)

  inductive FilterTypeParameters where
    | empty
    | nilField
    | field (typ : FilterTypeExpr) (rest : FilterTypeParameters)
end

structure FilterTypeFieldResult (σ : Type) where
  panicked : Bool
  removed : Bool
  state : σ

abbrev FilterTypeFieldList (σ : Type) := Bool → Option Nat → Bool → Nat → σ → FilterTypeFieldResult σ

structure FilterTypeTraversalResult (σ : Type) where
  panicked : Bool
  state : σ

private inductive FilterTypeAction where
  | panic
  | fields (parent : Option Nat) (isInterface : Bool) (identity : Nat)

mutual
  private def filterTypeActions (parent : Option Nat) : FilterTypeExpr → List FilterTypeAction
    | .ignored | .unary false _ | .binary false _ _ => []
    | .invalid => [.panic]
    | .paren child | .star child | .unary true child | .array child | .channel child =>
      filterTypeActions none child
    | .binary true left right | .map left right =>
      filterTypeActions none left ++ filterTypeActions none right
    | .structureType id => [.fields parent false id]
    | .interfaceType id => [.fields parent true id]
    | .function typeParams params results =>
      parameterActions typeParams ++ parameterActions params ++ parameterActions results

  private def parameterActions : FilterTypeParameters → List FilterTypeAction
    | .empty => []
    | .nilField => [.panic]
    | .field typ rest => filterTypeActions none typ ++ parameterActions rest
end

private def runTypeActions (receiver : Bool) (delegate : FilterTypeFieldList σ)
    (mark : Nat → σ → σ) : List FilterTypeAction → σ → FilterTypeTraversalResult σ
  | [], state => ⟨false, state⟩
  | .panic :: _, state => ⟨true, state⟩
  | .fields parent isInterface id :: rest, state =>
    let filtered := delegate receiver parent isInterface id state
    if filtered.panicked then ⟨true, filtered.state⟩
    else runTypeActions receiver delegate mark rest
      (if filtered.removed then mark id filtered.state else filtered.state)

/-- Go 1.27.0, src/go/doc/exports.go:170–207. Recursively lower the
    dispatch to a sequence of field-list calls and possible nil
    dereferences. Calls are executed in Go order and stop at panic.
    Field-list filtering is a stateful, identity-keyed projection. -/
def filterType (receiver : Bool) (parent : Option Nat) (typ : FilterTypeExpr)
    (state : σ) (delegate : FilterTypeFieldList σ) (mark : Nat → σ → σ) : FilterTypeTraversalResult σ :=
  runTypeActions receiver delegate mark (filterTypeActions parent typ) state

private theorem runTypeActions_append (receiver : Bool) (delegate : FilterTypeFieldList σ)
    (mark : Nat → σ → σ) (first last : List FilterTypeAction) (state : σ) :
    let prefixResult := runTypeActions receiver delegate mark first state
    runTypeActions receiver delegate mark (first ++ last) state =
      if prefixResult.panicked then prefixResult else
        runTypeActions receiver delegate mark last prefixResult.state := by
  induction first generalizing state with
  | nil => rfl
  | cons action rest ih =>
    cases action with
    | panic => rfl
    | fields parent isInterface id =>
      by_cases failed : (delegate receiver parent isInterface id state).panicked = true
      · simp [runTypeActions, failed]
      · simp [runTypeActions, failed, ih]

theorem filterType_pair (receiver : Bool) (parent : Option Nat) (left right : FilterTypeExpr)
    (state : σ) (delegate : FilterTypeFieldList σ) (mark : Nat → σ → σ) :
    let first := filterType receiver none left state delegate mark
    let expected := if first.panicked then first else
      filterType receiver none right first.state delegate mark
    filterType receiver parent (.binary true left right) state delegate mark = expected ∧
    filterType receiver parent (.map left right) state delegate mark = expected := by
  simp only [filterType, filterTypeActions, runTypeActions_append, and_self]
  rfl

theorem filterType_function (receiver : Bool) (parent : Option Nat)
    (typeParams params results : FilterTypeParameters) (state : σ)
    (delegate : FilterTypeFieldList σ) (mark : Nat → σ → σ) :
    let first := runTypeActions receiver delegate mark (parameterActions typeParams) state
    let second := runTypeActions receiver delegate mark (parameterActions params) first.state
    filterType receiver parent (.function typeParams params results) state delegate mark =
      if first.panicked then first else if second.panicked then second else
        runTypeActions receiver delegate mark (parameterActions results) second.state := by
  simp only [filterType, filterTypeActions, List.append_assoc, runTypeActions_append]

theorem filterType_fieldList (receiver : Bool) (parent : Option Nat) (id : Nat) (state : σ)
    (delegate : FilterTypeFieldList σ) (mark : Nat → σ → σ) (isInterface : Bool) :
    let result := delegate receiver parent isInterface id state
    filterType receiver parent (if isInterface then .interfaceType id else .structureType id)
      state delegate mark =
      ⟨result.panicked, if result.panicked || !result.removed then result.state
        else mark id result.state⟩ := by
  have finish (result : FilterTypeFieldResult σ) :
      (if result.panicked then (⟨true, result.state⟩ : FilterTypeTraversalResult σ)
       else ⟨false, if result.removed then mark id result.state else result.state⟩) =
        ⟨result.panicked, if result.panicked || !result.removed then result.state
          else mark id result.state⟩ := by
    rcases result with ⟨failed, removed, state⟩
    cases failed <;> cases removed <;> rfl
  cases isInterface <;> exact finish _

theorem filterType_ignored (receiver : Bool) (parent : Option Nat) (x y : FilterTypeExpr)
    (state : σ) (delegate : FilterTypeFieldList σ) (mark : Nat → σ → σ) :
    filterType receiver parent .ignored state delegate mark = ⟨false, state⟩ ∧
    filterType receiver parent (.unary false x) state delegate mark = ⟨false, state⟩ ∧
    filterType receiver parent (.binary false x y) state delegate mark = ⟨false, state⟩ :=
  ⟨rfl, rfl, rfl⟩

theorem filterType_wrappers (receiver : Bool) (parent : Option Nat) (child : FilterTypeExpr)
    (state : σ) (delegate : FilterTypeFieldList σ) (mark : Nat → σ → σ) :
    let inner := filterType receiver none child state delegate mark
    filterType receiver parent (.paren child) state delegate mark = inner ∧
    filterType receiver parent (.star child) state delegate mark = inner ∧
    filterType receiver parent (.unary true child) state delegate mark = inner ∧
    filterType receiver parent (.array child) state delegate mark = inner ∧
    filterType receiver parent (.channel child) state delegate mark = inner :=
  ⟨rfl, rfl, rfl, rfl, rfl⟩

end GoLean.Go.Doc
