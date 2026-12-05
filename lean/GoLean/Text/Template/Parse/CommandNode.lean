namespace GoLean.Text.Template.Parse

structure CommandFields where
  nodeType : Int
  pos : Int
  tree : Int
  args : Option (List Nat)
  identity : Nat

abbrev CommandBuffer := Option (List Nat)
abbrev CommandWriteResult := Bool × CommandBuffer
abbrev CommandWriteArg := Nat → CommandBuffer → CommandWriteResult
abbrev CommandCopyArg := Nat → Except Unit Nat

/-- Go 1.27.0, src/text/template/parse/node.go:305–307.
Argument tags preserve opaque interface values including nil or typed nil. -/
def commandAppend (node : Option CommandFields) (arg : Nat) : Option CommandFields :=
  node.map fun old => {old with args := some (old.args.getD [] ++ [arg])}

private def commandWriteBytes (bytes : List Nat) (state : CommandWriteResult) : CommandWriteResult :=
  match state with
  | (true, some initial) => (true, some (initial ++ bytes))
  | (_, buffer) => (false, buffer)

private def commandWriteArgs (isPipe : Nat → Bool) (writeArg : CommandWriteArg) :
    List Nat → Bool → CommandWriteResult → CommandWriteResult
  | [], _, state => state
  | arg :: rest, first, state =>
    let spaced := if first then state else commandWriteBytes [32] state
    let before := if isPipe arg then commandWriteBytes [40] spaced else spaced
    let middle := if before.1 then writeArg arg before.2 else before
    let after := if isPipe arg then commandWriteBytes [41] middle else middle
    if after.1 then commandWriteArgs isPipe writeArg rest false after else after

/-- Go 1.27.0, src/text/template/parse/node.go:315–328. -/
def commandWriteTo (node : Option CommandFields) (builder : CommandBuffer)
    (isPipe : Nat → Bool) (writeArg : CommandWriteArg) : CommandWriteResult :=
  match node with
  | none => (false, builder)
  | some old => commandWriteArgs isPipe writeArg (old.args.getD []) true (true, builder)

/-- Go 1.27.0, src/text/template/parse/node.go:309–313. -/
def commandString (node : Option CommandFields) (isPipe : Nat → Bool)
    (writeArg : CommandWriteArg) : Option (List Nat) :=
  let written := commandWriteTo node (some []) isPipe writeArg
  if written.1 then written.2 else none

/-- Go 1.27.0, src/text/template/parse/node.go:330–332. -/
def commandTree (node : Option CommandFields) : Option Int :=
  node.map CommandFields.tree

private def copyArgs (copyArg : CommandCopyArg) :
    List Nat → Option CommandFields → Except Unit (Option CommandFields)
  | [], fresh => .ok fresh
  | arg :: rest, fresh => do
    let copied ← copyArg arg
    copyArgs copyArg rest (commandAppend fresh copied)

/-- Go 1.27.0, src/text/template/parse/node.go:301–303 and 334–343.
An ok none represents a returned typed-nil *CommandNode. The fresh
command starts with nil Args and each delegated result is appended. -/
def commandCopy (node : Option CommandFields) (copyArg : CommandCopyArg) :
    Except Unit (Option CommandFields) :=
  match node with
  | none => .ok none
  | some old =>
    copyArgs copyArg (old.args.getD []) (some ⟨4, old.pos, old.tree, none, old.identity + 1⟩)

theorem commandAppend_spec (node : Option CommandFields) (arg : Nat) :
    commandAppend node arg =
      match node with
      | none => none
      | some old => some ⟨old.nodeType, old.pos, old.tree, some (old.args.getD [] ++ [arg]), old.identity⟩ := by
  cases node <;> rfl

theorem commandTree_spec (node : Option CommandFields) :
    commandTree node =
      match node with | none => none | some old => some old.tree := by
  cases node <;> rfl

theorem commandCopy_nil (copyArg : CommandCopyArg) : commandCopy none copyArg = .ok none := rfl

private theorem copyArgs_spec (copyArg : CommandCopyArg) (args : List Nat) (fresh : CommandFields) :
    copyArgs copyArg args (some fresh) =
      (args.mapM copyArg).map fun copied =>
        some {fresh with args := if copied.isEmpty then fresh.args else some (fresh.args.getD [] ++ copied)} := by
  induction args generalizing fresh with
  | nil => rfl
  | cons arg rest ih =>
    cases h : copyArg arg with
    | error err => simp [copyArgs, List.mapM_cons, h, Except.map] <;> rfl
    | ok arg' =>
      rw [copyArgs]
      simp only [h, bind, Except.bind, commandAppend, Option.map_some, ih, List.mapM_cons]
      cases hr : rest.mapM copyArg with
      | error err => rfl
      | ok copied => cases copied <;> simp [Except.map, List.append_assoc] <;> rfl

theorem commandCopy_spec (old : CommandFields) (copyArg : CommandCopyArg) :
    commandCopy (some old) copyArg = ((old.args.getD []).mapM copyArg).map fun args =>
      some ⟨4, old.pos, old.tree, if args.isEmpty then none else some args, old.identity + 1⟩ := by
  rw [commandCopy, copyArgs_spec]
  rfl

private def renderedArgument (isPipe : Nat → Bool) (payload : Nat → List Nat) (arg : Nat) :
    List Nat :=
  if isPipe arg then [40] ++ payload arg ++ [41] else payload arg

private theorem commandWriteArgs_success (args : List Nat) (first : Bool) (initial : List Nat)
    (isPipe : Nat → Bool) (payload : Nat → List Nat) :
    commandWriteArgs isPipe (fun arg builder => (true, builder.map (· ++ payload arg)))
      args first (true, some initial) =
      (true, some (initial ++ (if first || args.isEmpty then [] else [32]) ++
        List.intercalate [32] (args.map (renderedArgument isPipe payload)))) := by
  induction args generalizing first initial with
  | nil => simp [commandWriteArgs, List.intercalate]
  | cons arg rest ih =>
    rw [commandWriteArgs]
    cases first <;> cases h : isPipe arg <;>
      simp only [commandWriteBytes, Bool.false_eq_true, ite_false, ite_true,
        Option.map_some] <;>
      rw [ih] <;> cases rest <;>
      simp [renderedArgument, h, List.intercalate, List.append_assoc]

theorem commandWriteTo_success (old : CommandFields) (initial : List Nat)
    (isPipe : Nat → Bool) (payload : Nat → List Nat) :
    commandWriteTo (some old) (some initial) isPipe (fun arg builder => (true, builder.map (· ++ payload arg))) =
      (true, some (initial ++ List.intercalate [32]
        ((old.args.getD []).map (renderedArgument isPipe payload)))) := by
  simpa [commandWriteTo] using commandWriteArgs_success (old.args.getD []) true initial isPipe payload

theorem commandWriteTo_nil (builder : CommandBuffer) (isPipe : Nat → Bool) (writeArg : CommandWriteArg) :
    commandWriteTo none builder isPipe writeArg = (false, builder) := rfl

theorem commandWriteTo_firstFailure (old : CommandFields) (arg : Nat) (args : List Nat)
    (shape : old.args.getD [] = arg :: args) (isPipe : Nat → Bool) (writeArg : CommandWriteArg)
    (initial partialBytes : List Nat)
    (failed : writeArg arg (some (initial ++ if isPipe arg then [40] else [])) = (false, some partialBytes)) :
    commandWriteTo (some old) (some initial) isPipe writeArg = (false, some partialBytes) := by
  cases h : isPipe arg <;>
    simp [commandWriteTo, shape, commandWriteArgs, commandWriteBytes, h] at failed ⊢ <;>
    simp [failed]

theorem commandString_spec (node : Option CommandFields) (isPipe : Nat → Bool) (writeArg : CommandWriteArg) :
    commandString node isPipe writeArg =
      match commandWriteTo node (some []) isPipe writeArg with
      | (true, bytes) => bytes
      | (false, _) => none := by
  unfold commandString
  cases h : commandWriteTo node (some []) isPipe writeArg with
  | mk ok bytes => cases ok <;> rfl

end GoLean.Text.Template.Parse
