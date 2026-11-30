import GoLean.Go.Types.TermAlgebra

namespace GoLean.Go.Types.TermList

open TermAlgebra (Set Term TypeView)

structure Entry where
  id : Nat
  term : Set

abbrev Terms := List Entry

def termListString (terms : Terms) : String :=
  if terms.isEmpty then "∅"
  else String.intercalate " | " (terms.map (TermAlgebra.termString ∘ Entry.term))

def isEmpty (terms : Terms) : Bool := terms.all fun e => e.term.isNone

def isAll (terms : Terms) : Bool :=
  terms.any fun e => match e.term with
    | some t => t.typ.isNone
    | none => false

private inductive Merge where
  | universe
  | remaining (head : Entry) (tail : Terms)

private def merge (head : Entry) : Terms → Merge
  | [] => .remaining head []
  | entry :: rest =>
    if entry.term.isNone then merge head rest
    else
      match TermAlgebra.union head.term entry.term with
      | (.left, .right) =>
        match merge head rest with
        | .universe => .universe
        | .remaining next tail => .remaining next (entry :: tail)
      | (choice, _) =>
        let selected := if choice = .right then entry else head
        if isAll [selected] then .universe else merge selected rest

private def normWithFuel (shared : Entry) : Nat → Terms → Terms
  | 0, _ | _, [] => []
  | n + 1, head :: rest =>
    if head.term.isNone then normWithFuel shared n rest
    else
      match merge head rest with
      | .universe => [shared]
      | .remaining next tail => next :: normWithFuel shared n tail

/-- Retain the selected term pointer at the earliest position.
    A universe encountered in an actual merge returns the shared list. -/
def norm (shared : Entry) (terms : Terms) : Terms :=
  normWithFuel shared terms.length terms

structure UnionResult where
  terms : Terms
  leftBacking : Terms

/-- Go append writes the right operands into a spare tail when they fit.
    The observable left backing is supplied independently of the slice. -/
def union (shared : Entry) (left right spare : Terms) : UnionResult :=
  let tail := if right.length ≤ spare.length then right ++ spare.drop right.length else spare
  ⟨norm shared (left ++ right), left ++ tail⟩

def intersect (shared : Entry) (left right : Terms) : Terms :=
  if isEmpty left || isEmpty right then [] else
    norm shared (left.flatMap fun x =>
      right.filterMap fun y =>
        match TermAlgebra.intersect x.term y.term with
        | .empty => none
        | .left => some x
        | .right => some y)

def includes (terms : Terms) (candidate : TypeView) : Bool :=
  terms.any fun x => TermAlgebra.includes x.term candidate

def supersetOf (terms : Terms) (term : Set) : Bool :=
  terms.any fun x => TermAlgebra.subsetOf term x.term

def subsetOf (left right : Terms) : Bool :=
  if isEmpty right then isEmpty left
  else left.all fun x => supersetOf right x.term

def equal (left right : Terms) : Bool := subsetOf left right && subsetOf right left

theorem termListString_empty : termListString [] = "∅" := rfl
theorem isEmpty_nil (id : Nat) : isEmpty [⟨id,none⟩] = true := rfl
theorem isAll_universe (id : Nat) (tilde : Bool) : isAll [⟨id,some ⟨tilde,none⟩⟩] = true := rfl
theorem norm_single (u : Entry) (id : Nat) (t : Term) :
    norm u [⟨id,some t⟩] = [⟨id,some t⟩] := rfl
theorem norm_shared (u : Entry) (a b : Nat) :
    norm u [⟨a,some ⟨false,none⟩⟩, ⟨b,some ⟨true,none⟩⟩] = [u] := rfl
theorem union_spare (u a b : Entry) :
    (union u [] [a] [b]).leftBacking = [a] := rfl
theorem intersect_empty (u : Entry) (xs : Terms) : intersect u [] xs = [] := rfl
theorem includes_empty (t : TypeView) : includes [] t = false := rfl
theorem supersetOf_empty (t : Set) : supersetOf [] t = false := rfl
theorem subsetOf_empty (xs : Terms) : subsetOf xs [] = isEmpty xs := rfl
theorem equal_empty : equal [] [] = true := rfl

end GoLean.Go.Types.TermList
