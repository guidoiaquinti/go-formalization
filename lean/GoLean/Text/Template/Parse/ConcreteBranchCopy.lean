import GoLean.Text.Template.Parse.BranchNode

namespace GoLean.Text.Template.Parse

abbrev BranchChildCopy := Option Nat → Except Unit (Option Nat) × List Nat
abbrev ConcreteBranchResult := Option BranchCopy × List Nat

private def copyConcreteBranch (kind : BranchKind) (node : Option BranchFields)
    (copyPipe copyBody copyElse : BranchChildCopy) : ConcreteBranchResult :=
  match node with
  | none => (none, [])
  | some old =>
    let (pipe, pipeEffects) := copyPipe old.pipe
    match pipe with
    | .error () => (none, pipeEffects)
    | .ok pipe =>
      let (body, bodyEffects) := copyBody old.body
      match body with
      | .error () => (none, pipeEffects ++ bodyEffects)
      | .ok body =>
        let (elseBody, elseEffects) := copyElse old.elseBody
        let effects := pipeEffects ++ bodyEffects ++ elseEffects
        match elseBody with
        | .error () => (none, effects)
        | .ok elseBody =>
          (some (.node kind {old with
            nodeType := branchKindTag kind
            identity := old.identity + 1
            pipe := pipe
            body := body
            elseBody := elseBody}), effects)

/-- Go 1.27.0, src/text/template/parse/node.go:911–917. -/
def ifNodeCopy := copyConcreteBranch .ifNode

/-- Go 1.27.0, src/text/template/parse/node.go:958–964. -/
def rangeNodeCopy := copyConcreteBranch .rangeNode

/-- Go 1.27.0, src/text/template/parse/node.go:971–977. -/
def withNodeCopy := copyConcreteBranch .withNode

private def namedCopySpec (kind : BranchKind) (node : Option BranchFields)
    (copyPipe copyBody copyElse : BranchChildCopy) : ConcreteBranchResult :=
  match node with
  | none => (none, [])
  | some old =>
    let pipe := copyPipe old.pipe
    let body := copyBody old.body
    let elseBody := copyElse old.elseBody
    let result := do
      let p ← pipe.1.toOption
      let b ← body.1.toOption
      let e ← elseBody.1.toOption
      return BranchCopy.node kind
        ⟨branchKindTag kind, old.pos, old.line, old.tree, p, b, e, old.identity + 1⟩
    let effects := pipe.2 ++ match pipe.1 with
      | .error () => []
      | .ok _ => body.2 ++ match body.1 with
        | .error () => []
        | .ok _ => elseBody.2
    (result, effects)

private theorem copyConcreteBranch_spec (kind : BranchKind) (node : Option BranchFields)
    (copyPipe copyBody copyElse : BranchChildCopy) :
    copyConcreteBranch kind node copyPipe copyBody copyElse =
      namedCopySpec kind node copyPipe copyBody copyElse := by
  cases node with
  | none => rfl
  | some old =>
    cases hPipe : copyPipe old.pipe with
    | mk pipe pipeEffects =>
      cases pipe with
      | error err => cases err; simp [copyConcreteBranch, namedCopySpec, hPipe, Except.toOption]
      | ok pipe =>
        cases hBody : copyBody old.body with
        | mk body bodyEffects =>
          cases body with
          | error err => cases err; simp [copyConcreteBranch, namedCopySpec, hPipe, hBody, Except.toOption]
          | ok body =>
            cases hElse : copyElse old.elseBody with
            | mk elseBody elseEffects =>
              cases elseBody with
              | error err =>
                cases err
                simp [copyConcreteBranch, namedCopySpec, hPipe, hBody, hElse, Except.toOption, List.append_assoc]
              | ok elseBody =>
                simp [copyConcreteBranch, namedCopySpec, hPipe, hBody, hElse, Except.toOption,
                  List.append_assoc] <;> rfl

theorem ifNodeCopy_spec (node : Option BranchFields) (copyPipe copyBody copyElse : BranchChildCopy) :
    ifNodeCopy node copyPipe copyBody copyElse = namedCopySpec .ifNode node copyPipe copyBody copyElse :=
  copyConcreteBranch_spec .ifNode node copyPipe copyBody copyElse

theorem rangeNodeCopy_spec (node : Option BranchFields) (copyPipe copyBody copyElse : BranchChildCopy) :
    rangeNodeCopy node copyPipe copyBody copyElse = namedCopySpec .rangeNode node copyPipe copyBody copyElse :=
  copyConcreteBranch_spec .rangeNode node copyPipe copyBody copyElse

theorem withNodeCopy_spec (node : Option BranchFields) (copyPipe copyBody copyElse : BranchChildCopy) :
    withNodeCopy node copyPipe copyBody copyElse = namedCopySpec .withNode node copyPipe copyBody copyElse :=
  copyConcreteBranch_spec .withNode node copyPipe copyBody copyElse

end GoLean.Text.Template.Parse
