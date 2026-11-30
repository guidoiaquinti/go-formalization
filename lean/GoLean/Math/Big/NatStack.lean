import Init

namespace GoLean.Math.Big.NatStack

-- Backing includes inactive words that a later allocation can expose.
structure Inner where
  backing : List Nat
  top : Nat
deriving Repr, DecidableEq

abbrev Stack := Option Inner

def getStack : Stack := none

def getStackInner (pooled : Option Inner) : Inner :=
  pooled.getD ⟨[], 0⟩

def innerFree (s : Inner) : Inner :=
  { s with top := 0 }

def innerSave (s : Inner) : Nat :=
  s.top

def innerRestore (s : Inner) (mark : Nat) : Inner :=
  { s with top := mark }

def innerNat (s : Inner) (count : Nat) : Inner × List Nat :=
  let top := s.top + (count + 3) / 4 * 4
  let backing := s.backing ++ List.replicate (top - s.backing.length) 0
  let backing := if count == 0 then backing else backing.set s.top 0xfedcb
  (⟨backing, top⟩, (backing.drop s.top).take count)

-- The wrapper retains its installed inner pointer when it releases it.
def stackFree (s : Stack) : Stack :=
  s.map innerFree

def stackSave (s : Stack) : Nat :=
  (s.map innerSave).getD 0

def stackRestore (s : Stack) (mark : Nat) : Stack :=
  s.map (fun inner => innerRestore inner mark)

def stackNat (s : Stack) (pooled : Option Inner) (count : Nat) : Stack × List Nat :=
  match s with
  | none =>
    if count ≤ 4 then
      (none, if count == 0 then [] else 0xabcdef :: List.replicate (count - 1) 0)
    else
      let (inner, words) := innerNat (getStackInner pooled) count
      (some inner, words)
  | some inner =>
    let (inner, words) := innerNat inner count
    (some inner, words)

theorem getStack_isEmpty : getStack = none := rfl

theorem getStackInner_reuses (s : Inner) : getStackInner (some s) = s := rfl

theorem innerFree_retainsBacking (s : Inner) :
    (innerFree s).backing = s.backing ∧ (innerFree s).top = 0 := ⟨rfl, rfl⟩

theorem innerSave_isTop (s : Inner) : innerSave s = s.top := rfl

theorem innerRestore_retainsBacking (s : Inner) (mark : Nat) :
    (innerRestore s mark).backing = s.backing ∧ (innerRestore s mark).top = mark := ⟨rfl, rfl⟩

theorem innerNat_rounds (s : Inner) (count : Nat) :
    (innerNat s count).1.top = s.top + (count + 3) / 4 * 4 := rfl

theorem stackFree_uninstalled : stackFree none = none := rfl

theorem stackSave_uninstalled : stackSave none = 0 := rfl

theorem stackRestore_uninstalled (mark : Nat) : stackRestore none mark = none := rfl

theorem stackNat_smallExample :
    stackNat none none 4 = (none, [0xabcdef, 0, 0, 0]) := rfl

end GoLean.Math.Big.NatStack
