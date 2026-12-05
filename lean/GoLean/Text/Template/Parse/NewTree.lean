namespace GoLean.Text.Template.Parse

/-- The maps are projected to identities, with zero denoting a nil map.
The backing tag is observable only when the slice has positive capacity. -/
structure ParseFunctionSlice where
  maps : List Nat
  capacity : Nat
  backing : Option Nat

structure ParseTokenInit where
  kind : Nat := 0
  pos : Nat := 0
  value : List Nat := []
  line : Nat := 0

structure ParseTreeState where
  parseName : List Nat := []
  root : Option Nat := none
  mode : Nat := 0
  text : List Nat := []
  lexer : Option Nat := none
  tokens : List ParseTokenInit := [{}, {}, {}]
  peekCount : Nat := 0
  vars : Option (List Nat) := none
  treeSet : Option Nat := none
  actionLine : Nat := 0
  rangeDepth : Nat := 0
  stackDepth : Nat := 0
  leftDelim : List Nat := []
  rightDelim : List Nat := []

structure NewParseTree where
  name : List Nat
  funcs : Option ParseFunctionSlice
  state : ParseTreeState
  identity : Nat

/-- Go 1.27.0, src/text/template/parse/parse.go:148–153.
Initialize the name and assign the variadic slice header directly.
All other fields in the composite literal are omitted and zero initialized. -/
def parseNew (name : List Nat) (funcs : Option ParseFunctionSlice) (next : Nat) :
    NewParseTree × Nat :=
  (⟨name, funcs, {}, next⟩, next + 1)

theorem parseNew_fields (name : List Nat) (funcs : Option ParseFunctionSlice) (next : Nat) :
    let allocated := (parseNew name funcs next).1
    allocated.name = name ∧ allocated.funcs = funcs ∧
      allocated.state = ⟨[], none, 0, [], none, [⟨0, 0, [], 0⟩, ⟨0, 0, [], 0⟩, ⟨0, 0, [], 0⟩],
        0, none, none, 0, 0, 0, [], []⟩ := ⟨rfl, rfl, rfl⟩

theorem parseNew_fresh (firstName secondName : List Nat)
    (firstFuncs secondFuncs : Option ParseFunctionSlice) (next : Nat) :
    let first := parseNew firstName firstFuncs next
    let second := parseNew secondName secondFuncs first.2
    first.1.identity ≠ second.1.identity := Nat.ne_of_lt (Nat.lt_succ_self _)

end GoLean.Text.Template.Parse
