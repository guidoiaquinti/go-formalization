import Init.Data.BitVec.Basic

namespace GoLean.Encoding.Gob

structure LocalTypeID where
  identity : Nat
  value : BitVec 32

/-- Go 1.27.0 encoding/gob/type.go:197–205. Read the current ID,
    and only on zero store the old length and append the same pointer.
    An absent descriptor projects a panic while reading its ID. -/
def gobSetTypeId (typ : Option LocalTypeID) (table : List Nat) :
    Option LocalTypeID × List Nat :=
  match typ with
  | none => (none, table)
  | some entry =>
    if entry.value = 0 then
      (some { entry with value := BitVec.ofNat 32 table.length }, table ++ [entry.identity])
    else
      (some entry, table)

theorem gobSetTypeId_assign (entry : LocalTypeID) (table : List Nat)
    (unassigned : entry.value = 0) :
    gobSetTypeId (some entry) table =
      (some ⟨entry.identity, BitVec.ofNat 32 table.length⟩, table ++ [entry.identity]) := by
  simp [gobSetTypeId, unassigned]

theorem gobSetTypeId_keep (entry : LocalTypeID) (table : List Nat) (assigned : entry.value ≠ 0) :
    gobSetTypeId (some entry) table = (some entry, table) := by
  exact ite_eq_right assigned

theorem gobSetTypeId_nil (table : List Nat) :
    gobSetTypeId none table = (none, table) := rfl

end GoLean.Encoding.Gob
