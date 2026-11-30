import Init.Data.List.Sort.Lemmas

namespace GoLean.Go.Types.ScopeMetadata

structure Binding where
  name : String
  identity : Nat
  parent : Nat

structure ScopeView where
  identity : Nat
  parent : Nat
  number : Nat
  start : Nat
  ending : Nat
  children : List Nat := []
  bindings : List Binding := []

def newScope (scopes : List ScopeView) (parent id start ending : Nat) : List ScopeView :=
  let number := if parent ≤ 1 then 0 else
    ((scopes.find? (fun s => s.identity == parent)).map (·.children.length)).getD 0 + 1
  let updated := if parent ≤ 1 then scopes else
    scopes.map (fun s => if s.identity == parent then {s with children := s.children ++ [id]} else s)
  updated ++ [⟨id,parent,number,start,ending,[],[]⟩]

def scopeParent (s : ScopeView) : Nat := s.parent
def scopeLen (s : ScopeView) : Nat := s.bindings.length
def scopeNames (s : ScopeView) : List String := (s.bindings.map (·.name)).mergeSort (· ≤ ·)
def scopeNumChildren (s : ScopeView) : Nat := s.children.length
def scopeChild (s : ScopeView) (i : Nat) : Option Nat := s.children[i]?
def scopeChildren (s : ScopeView) (limit : Nat) : List Nat := s.children.take limit
def scopePos (s : ScopeView) : Nat := s.start
def scopeEnd (s : ScopeView) : Nat := s.ending
def scopeContains (s : ScopeView) (p : Nat) : Bool := s.start ≤ p && p < s.ending

def scopeInnermost (scopes : List ScopeView) (p : Nat) : Nat → Nat → Option Nat
  | 0, _ => none
  | fuel+1, id => do
    let s ← scopes.find? (fun s => s.identity == id)
    if s.parent == 1 then
      s.children.findSome? (scopeInnermost scopes p fuel)
    else if scopeContains s p then
      (s.children.findSome? (scopeInnermost scopes p fuel)).or (some id)
    else none

def scopeLookup (s : ScopeView) (name : String) : Option Binding :=
  s.bindings.find? (fun b => b.name == name)

def scopeInsert (s : ScopeView) (obj : Binding) : ScopeView × Option Binding × Nat :=
  match scopeLookup s obj.name with
  | some old => (s,some old,obj.parent)
  | none =>
    let parent := if obj.parent == 0 then s.identity else obj.parent
    ({s with bindings := s.bindings ++ [{obj with parent}]}, none, parent)

private def blank : ScopeView := ⟨2,0,0,10,57,[],[]⟩

theorem newScope_root : newScope [] 1 2 0 0 = [⟨2,1,0,0,0,[],[]⟩] := rfl
theorem scopeParent_stored (s : ScopeView) : scopeParent s = s.parent := rfl
theorem scopeLen_empty : scopeLen blank = 0 := rfl
theorem scopeNames_empty : scopeNames blank = [] := by simp [scopeNames, blank]
theorem scopeNumChildren_empty : scopeNumChildren blank = 0 := rfl
theorem scopeChild_first (s : ScopeView) (first : Nat) (rest : List Nat) :
    scopeChild {s with children := first :: rest} 0 = some first := rfl
theorem scopeChildren_stops (s : ScopeView) (first second : Nat) (rest : List Nat) :
    scopeChildren {s with children := first :: second :: rest} 1 = [first] := rfl
theorem scopePos_stored (s : ScopeView) : scopePos s = s.start := rfl
theorem scopeEnd_stored (s : ScopeView) : scopeEnd s = s.ending := rfl
theorem scopeContains_end : scopeContains blank 57 = false := rfl
theorem scopeInnermost_boundary : scopeInnermost [blank] 57 1 2 = none := rfl
theorem scopeLookup_empty (name : String) : (scopeLookup blank name).isNone = true := rfl
theorem scopeInsert_first : (scopeInsert blank ⟨"A",5,0⟩).2.2 = 2 := rfl

end GoLean.Go.Types.ScopeMetadata
