namespace GoLean.Text.Template.Parse

structure LifecycleFuncMap where
  breakNonNil : Bool
  continueNonNil : Bool

structure LifecycleFunctions where
  maps : List (Option LifecycleFuncMap)
  capacity : Nat

structure LifecycleLexerOptions where
  emitComment : Bool
  breakOK : Bool
  continueOK : Bool

structure LifecycleLexer where
  identity : Nat
  options : LifecycleLexerOptions
  untouched : Nat

structure LifecycleTree where
  root : Option Nat
  mode : Nat
  lexer : Option LifecycleLexer
  vars : Option (List (List Nat))
  funcs : Option LifecycleFunctions
  treeSet : Option Nat
  stackDepth : Int
  untouched : Nat

private def functionActive (maps : Option LifecycleFunctions) (present : LifecycleFuncMap → Bool) : Bool :=
  ((maps.map LifecycleFunctions.maps).getD []).any (fun entry => entry.any present)

private def lifecycleOptions (mode : Nat) (funcs : Option LifecycleFunctions) : LifecycleLexerOptions :=
  ⟨mode.testBit 0, !functionActive funcs LifecycleFuncMap.breakNonNil,
    !functionActive funcs LifecycleFuncMap.continueNonNil⟩

/-- Go 1.27.0, src/text/template/parse/parse.go:237–249,838–848.
Install the parser fields before setting the supplied lexer's options.
A nil lexer fails only after the parser field assignments. -/
def parseTreeStartParse (tree : Option LifecycleTree) (funcs : Option LifecycleFunctions)
    (lexer : Option LifecycleLexer) (treeSet : Option Nat) : Bool × Option LifecycleTree :=
  match tree with
  | none => (true, none)
  | some old =>
    let assigned := {
      old with
      root := none
      lexer := lexer
      vars := some [[36]]
      funcs := funcs
      treeSet := treeSet
      stackDepth := 0
    }
    match lexer with
    | none => (true, some assigned)
    | some supplied =>
      let updated := {supplied with options := lifecycleOptions old.mode funcs}
      (false, some {assigned with lexer := some updated})

/-- Go 1.27.0, src/text/template/parse/parse.go:251–257. -/
def parseTreeStopParse (tree : Option LifecycleTree) : Option LifecycleTree :=
  tree.map fun old => {old with lexer := none, vars := none, funcs := none, treeSet := none}

theorem parseTreeStartParse_fields (old : LifecycleTree) (funcs : Option LifecycleFunctions)
    (lexer : Option LifecycleLexer) (treeSet : Option Nat) :
    parseTreeStartParse (some old) funcs lexer treeSet =
      (lexer.isNone, some ⟨none, old.mode,
        lexer.map (fun supplied => ⟨supplied.identity, lifecycleOptions old.mode funcs, supplied.untouched⟩),
        some [[36]], funcs, treeSet, 0, old.untouched⟩) := by
  cases lexer <;> rfl

theorem parseTreeStartParse_nil (funcs : Option LifecycleFunctions) (lexer : Option LifecycleLexer)
    (treeSet : Option Nat) : parseTreeStartParse none funcs lexer treeSet = (true, none) := rfl

theorem parseTreeStopParse_spec (tree : Option LifecycleTree) :
    parseTreeStopParse tree =
      match tree with
      | none => none
      | some old => some ⟨old.root, old.mode, none, none, none, none, old.stackDepth, old.untouched⟩ := by
  cases tree <;> rfl

end GoLean.Text.Template.Parse
