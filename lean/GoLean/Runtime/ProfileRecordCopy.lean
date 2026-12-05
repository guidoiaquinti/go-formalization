import Init.Data.SInt.Lemmas
import Init.Data.List.Range

namespace GoLean.Runtime.ProfileRecordCopy

/-- Fixed public stack slots for Go 1.27.0 runtime/mprof.go:1002–1018,
1118–1133. Copy the original source prefix and clear unwritten slots. -/
def copyStack (stack : List Nat) : List Nat :=
  (List.range 32).map (fun i => (stack[i]?).getD 0)

structure MemoryRecord where
  allocBytes : Int64
  freeBytes : Int64
  allocObjects : Int64
  freeObjects : Int64
  slots : List Nat

def copyMemProfileRecord (size alloc free : Int64) (stack : List Nat) : MemoryRecord :=
  ⟨alloc * size, free * size, alloc, free, copyStack stack⟩

structure BlockRecord where
  count : Int64
  cycles : Int64
  slots : List Nat

def copyBlockProfileRecord (count cycles : Int64) (stack : List Nat) : BlockRecord :=
  ⟨count, cycles, copyStack stack⟩

theorem copyMemProfileRecord_accounting (size alloc free : Int64) (stack : List Nat) :
    let r := copyMemProfileRecord size alloc free stack
    r.allocBytes.toInt = (alloc.toInt * size.toInt).bmod (2 ^ 64) ∧
    r.freeBytes.toInt = (free.toInt * size.toInt).bmod (2 ^ 64) ∧
    r.allocObjects = alloc ∧ r.freeObjects = free ∧ r.slots.length = 32 := by
  simp [copyMemProfileRecord, copyStack]

theorem copyBlockProfileRecord_accounting (count cycles : Int64) (stack : List Nat) :
    let r := copyBlockProfileRecord count cycles stack
    r.count = count ∧ r.cycles = cycles ∧ r.slots.length = 32 := by
  simp [copyBlockProfileRecord, copyStack]

theorem copyMemProfileRecord_slot (size alloc free : Int64) (stack : List Nat)
    (index : Nat) (within : index < 32) :
    (copyMemProfileRecord size alloc free stack).slots[index]? =
      some ((stack[index]?).getD 0) := by
  simp [copyMemProfileRecord, copyStack, List.getElem?_range within]

theorem copyBlockProfileRecord_slot (count cycles : Int64) (stack : List Nat)
    (index : Nat) (within : index < 32) :
    (copyBlockProfileRecord count cycles stack).slots[index]? =
      some ((stack[index]?).getD 0) := by
  simp [copyBlockProfileRecord, copyStack, List.getElem?_range within]

end GoLean.Runtime.ProfileRecordCopy
