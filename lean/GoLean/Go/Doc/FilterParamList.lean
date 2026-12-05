namespace GoLean.Go.Doc

abbrev FilterParameterType (σ : Type) := Bool → Option Nat → Nat → σ → Bool × σ

structure FilterParamListResult (σ : Type) where
  panicked : Bool
  calls : List Nat
  state : σ

private def scanParamTypes (receiver : Bool) (filter : FilterParameterType σ) :
    List (Option Nat) → σ → FilterParamListResult σ
  | [], state => ⟨false, [], state⟩
  | none :: _, state => ⟨true, [], state⟩
  | some typ :: rest, state =>
    let (panicked, next) := filter receiver none typ state
    if panicked then ⟨true, [typ], next⟩
    else
      let tail := scanParamTypes receiver filter rest next
      ⟨tail.panicked, typ :: tail.calls, tail.state⟩

/-- Go 1.27.0, src/go/doc/exports.go:159–167. A missing list is a
    no-op, a missing field pointer panics, and a present field
    delegates with nil parent. Types are projected by identity, and
    the delegate threads all observable mutations, including failure. -/
def filterParamList (receiver : Bool) (fields : Option (List (Option Nat)))
    (state : σ) (filter : FilterParameterType σ) : FilterParamListResult σ :=
  match fields with
  | none => ⟨false, [], state⟩
  | some list => scanParamTypes receiver filter list state

theorem filterParamList_nil (receiver : Bool) (state : σ) (filter : FilterParameterType σ) :
    filterParamList receiver none state filter = ⟨false, [], state⟩ := rfl

theorem filterParamList_nilField (receiver : Bool) (state : σ) (filter : FilterParameterType σ)
    (tail : List (Option Nat)) :
    filterParamList receiver (some (none :: tail)) state filter = ⟨true, [], state⟩ := rfl

theorem filterParamList_dispatch (receiver : Bool) (state : σ) (filter : FilterParameterType σ)
    (typ : Nat) (tail : List (Option Nat)) :
    let (panicked, next) := filter receiver none typ state
    filterParamList receiver (some (some typ :: tail)) state filter =
      if panicked then ⟨true, [typ], next⟩
      else
        let result := filterParamList receiver (some tail) next filter
        ⟨result.panicked, typ :: result.calls, result.state⟩ := rfl

/-- A concatenation visits the suffix only after the prefix completes
    successfully, and passes the prefix's exact state to it. -/
theorem filterParamList_append (receiver : Bool) (state : σ) (filter : FilterParameterType σ)
    (leading trailing : List (Option Nat)) :
    let first := filterParamList receiver (some leading) state filter
    filterParamList receiver (some (leading ++ trailing)) state filter =
      if first.panicked then first else
        let suffix := filterParamList receiver (some trailing) first.state filter
        ⟨suffix.panicked, first.calls ++ suffix.calls, suffix.state⟩ := by
  induction leading generalizing state with
  | nil => rfl
  | cons field rest ih =>
    cases field with
    | none => rfl
    | some typ =>
      simp only [filterParamList, List.cons_append, scanParamTypes]
      cases called : filter receiver none typ state with
      | mk failed next =>
        cases failed with
        | true => rfl
        | false =>
          simp only [Bool.false_eq_true, ↓reduceIte]
          have composition := ih next
          simp only [filterParamList] at composition
          rw [composition]
          by_cases failedPrefix : (scanParamTypes receiver filter rest next).panicked = true
          · simp [failedPrefix]
          · simp [failedPrefix]

end GoLean.Go.Doc
