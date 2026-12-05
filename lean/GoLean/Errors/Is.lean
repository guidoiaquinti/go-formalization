namespace GoLean.Errors

/-- Results of Go interface equality and delegated methods, including panic. -/
inductive IsResult where
  | no
  | yes
  | panic
  deriving DecidableEq

inductive IsTree where
  | node (token : Nat) (isNil : Bool) (equality : IsResult)
      (custom : Option IsResult) (unwrapKind : Nat) (children : List IsTree)

def IsTree.isNil : IsTree → Bool
  | .node _ missing _ _ _ _ => missing

/-- The work list implements the tail call on single unwrap and depth-first
recursion on multiple unwrap in Go 1.27.0, src/errors/wrap.go:54–76.
A node records the result of equality and the outcome of delegations.
Kind 0 is absent, 1 is single, 2 is multiple, 3 is panicking unwrap.
Even trace entries are Is calls and odd entries are Unwrap calls. -/
def errorIsSearch (comparable : Bool) : Nat → List IsTree → IsResult × List Nat
  | 0, _ => (.no, [])
  | _, [] => (.no, [])
  | fuel + 1, .node token _ equality custom kind children :: rest =>
    let equality := if comparable then equality else .no
    match equality with
    | .yes => (.yes, [])
    | .panic => (.panic, [])
    | .no =>
      let calls := if custom.isSome then [2 * token] else []
      match custom.getD .no with
      | .yes => (.yes, calls)
      | .panic => (.panic, calls)
      | .no =>
        let (result, trace) :=
          if kind == 3 then (.panic, [])
          else
            let descendants := if kind == 1 then children.filter (! ·.isNil)
              else if kind == 2 then children else []
            errorIsSearch comparable fuel (descendants ++ rest)
        (result, calls ++ (if kind != 0 then [2 * token + 1] else []) ++ trace)

/-- Pinned public wrapper, including its nil short circuit before comparison
or method dispatch (Go 1.27.0, src/errors/wrap.go:45–52). -/
def errorIs (targetNil comparable : Bool) (fuel : Nat) (root : IsTree) :
    IsResult × List Nat :=
  if root.isNil || targetNil then
    (if root.isNil == targetNil then .yes else .no, [])
  else errorIsSearch comparable fuel [root]

theorem errorIs_bothNil (token fuel : Nat) (comparable : Bool) :
    errorIs true comparable fuel (.node token true .yes none 0 []) = (.yes, []) := rfl

theorem errorIs_nilTargetSuppressesMethods (root : IsTree) (fuel : Nat)
    (comparable : Bool) (present : root.isNil = false) :
    errorIs true comparable fuel root = (.no, []) := by
  simp [errorIs, present]

theorem errorIs_defersComparison (token fuel kind : Nat) (children : List IsTree) :
    errorIs false false (fuel + 1) (.node token false .panic (some .yes) kind children) =
      (.yes, [2 * token]) := rfl

theorem errorIsSearch_equalityFirst (token fuel kind : Nat) (missing : Bool)
    (custom : Option IsResult) (children rest : List IsTree) :
    errorIsSearch true (fuel + 1) (.node token missing .yes custom kind children :: rest) =
      (.yes, []) := rfl

theorem errorIsSearch_panicStops (token fuel kind : Nat) (wraps : List IsTree)
    (comparable : Bool) (rest : List IsTree) :
    errorIsSearch comparable (fuel + 1)
      (.node token false .no (some .panic) kind wraps :: rest) =
        (.panic, [2 * token]) := by
  cases comparable <;> rfl

theorem errorIsSearch_childrenBeforeSiblings (token fuel : Nat)
    (comparable : Bool) (children rest : List IsTree) :
    errorIsSearch comparable (fuel + 1) (.node token false .no (some .no) 2 children :: rest) =
      let (result, trace) := errorIsSearch comparable fuel (children ++ rest)
      (result, [2 * token, 2 * token + 1] ++ trace) := by
  cases comparable <;> rfl

theorem errorIsSearch_singleNilDoesNotMatch (token childToken fuel : Nat)
    (comparable : Bool) (rest : List IsTree) :
    errorIsSearch comparable (fuel + 1)
      (.node token false .no none 1 [.node childToken true .yes none 0 []] :: rest) =
        let (result, trace) := errorIsSearch comparable fuel rest
        (result, (2 * token + 1) :: trace) := by
  cases comparable <;> rfl

/-- A node either ends the search or contributes the ordered nodes to visit
before the remaining siblings. Trace entries record only invoked delegates. -/
private inductive IsStep where
  | stop (result : IsResult) (calls : List Nat)
  | visit (children : List IsTree) (calls : List Nat)

private def stepIs (comparable : Bool) : IsTree → IsStep
  | .node token _ equality custom kind children =>
    if comparable ∧ equality ≠ .no then .stop equality []
    else
      let calls := custom.toList.map (fun _ => 2 * token)
      if custom = some .yes then .stop .yes calls
      else if custom = some .panic then .stop .panic calls
      else if kind = 0 then .visit [] calls
      else
        let unwrapped := calls ++ [2 * token + 1]
        if kind = 3 then .stop .panic unwrapped
        else if kind = 1 then .visit (children.filter (! ·.isNil)) unwrapped
        else if kind = 2 then .visit children unwrapped
        else .visit [] unwrapped

/-- Exact one-node equation, including immediate equality or unwrap panic,
nil single-child suppression, and multiple-child traversal order. -/
theorem errorIsSearch_step (comparable : Bool) (fuel : Nat) (node : IsTree) (rest : List IsTree) :
    errorIsSearch comparable (fuel + 1) (node :: rest) =
      match stepIs comparable node with
      | .stop result calls => (result, calls)
      | .visit children calls =>
        let (result, trace) := errorIsSearch comparable fuel (children ++ rest)
        (result, calls ++ trace) := by
  rcases node with ⟨token, missing, equality, custom, kind, children⟩
  have kinds : kind = 0 ∨ kind = 1 ∨ kind = 2 ∨ kind = 3 ∨
      (kind ≠ 0 ∧ kind ≠ 1 ∧ kind ≠ 2 ∧ kind ≠ 3) := by omega
  rcases kinds with rfl | rfl | rfl | rfl | ⟨absent, single, multiple, panics⟩ <;>
    cases comparable <;> cases equality <;> cases custom <;>
    simp [errorIsSearch, stepIs, *] <;> split <;> rfl

theorem errorIs_spec (targetNil comparable : Bool) (fuel : Nat) (root : IsTree) :
    errorIs targetNil comparable fuel root =
      match root.isNil, targetNil with
      | true, true => (.yes, [])
      | true, false | false, true => (.no, [])
      | false, false => errorIsSearch comparable fuel [root] := by
  cases missing : root.isNil <;> cases targetNil <;> simp [errorIs, missing]

end GoLean.Errors
