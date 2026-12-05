import GoLean.Text.Template.Parse.TemplateNode

namespace GoLean.Text.Template.Parse

/-- A key maps to whether its interface value is nonnil. The input
represents a Go map, so keys within one map are unique. -/
abbrev FunctionBindings := List (List Nat × Bool)

private def activeBinding (name : List Nat) (bindings : Option FunctionBindings) : Bool :=
  ((bindings.bind fun entries => entries.find? (fun entry => entry.1 == name)).map Prod.snd).getD false

private def scanFunctionMaps (name : List Nat) : List (Option FunctionBindings) → Bool
  | [] => false
  | map :: rest => if activeBinding name map then true else scanFunctionMaps name rest

/-- Go 1.27.0, src/text/template/parse/parse.go:838–848.
A nil receiver panics. Nil slice and nil map projections have no
bindings. A nil interface value does not stop the search. -/
def parseTreeHasFunction (tree : Option (List (Option FunctionBindings))) (name : List Nat) :
    Option Bool :=
  tree.map (scanFunctionMaps name)

private theorem scanFunctionMaps_spec (name : List Nat) (maps : List (Option FunctionBindings)) :
    scanFunctionMaps name maps = true ↔ ∃ map ∈ maps, activeBinding name map = true := by
  induction maps with
  | nil => simp [scanFunctionMaps]
  | cons map rest ih =>
    cases h : activeBinding name map <;> simp [scanFunctionMaps, h, ih]

theorem parseTreeHasFunction_spec (maps : List (Option FunctionBindings)) (name : List Nat) :
    parseTreeHasFunction (some maps) name = some true ↔
      ∃ map ∈ maps, (map.bind fun entries => entries.find? (fun entry => entry.1 == name)).any Prod.snd = true := by
  have agrees (map : Option FunctionBindings) :
      activeBinding name map =
        (map.bind fun entries => entries.find? (fun entry => entry.1 == name)).any Prod.snd := by
    cases h : map.bind (fun entries => entries.find? (fun entry => entry.1 == name)) <;>
      simp [activeBinding, h]
  simp only [parseTreeHasFunction, Option.map_some, Option.some.injEq, scanFunctionMaps_spec, agrees]

theorem parseTreeHasFunction_nil (name : List Nat) : parseTreeHasFunction none name = none := rfl

/-- Go 1.27.0, src/text/template/parse/node.go:989–991.
The initializer stores the receiver and pipe pointers without
dereferencing them. Both may be nil. -/
def parseTreeNewTemplate (tree : Option TemplateNodeTree) (pos line : Int) (name : List Nat)
    (pipe : Option Nat) (next : Nat) : TemplateNodeFields × Nat :=
  (⟨17, pos, line, tree, name, pipe, next⟩, next + 1)

theorem parseTreeNewTemplate_spec (tree : Option TemplateNodeTree) (pos line : Int) (name : List Nat)
    (pipe : Option Nat) (next : Nat) :
    let allocated := (parseTreeNewTemplate tree pos line name pipe next).1
    allocated.nodeType = 17 ∧ allocated.pos = pos ∧ allocated.line = line ∧
      allocated.tree = tree ∧ allocated.pipe = pipe ∧ allocated.name = name :=
  ⟨rfl, rfl, rfl, rfl, rfl, rfl⟩

theorem parseTreeNewTemplate_fresh (tree : Option TemplateNodeTree) (pos line : Int) (name : List Nat)
    (pipe : Option Nat) (next : Nat) :
    let first := parseTreeNewTemplate tree pos line name pipe next
    let second := parseTreeNewTemplate tree pos line name pipe first.2
    first.1.identity ≠ second.1.identity := Nat.ne_of_lt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
