import GoLean.Runtime.StackRecord

namespace GoLean.Runtime.MemProfileStack

/-- Go 1.27.0 runtime/mprof.go:878–903. The memory counters are part of
the record but the stack accessor only inspects stack PC slots. -/
structure Record where
  allocBytes : Int
  freeBytes : Int
  allocObjects : Int
  freeObjects : Int
  slots : List Nat

def stack (record : Record) : List Nat :=
  StackRecord.stack record.slots

theorem stack_prefix (a f ao fo : Int) (before after : List Nat)
    (nonzero : ∀ x ∈ before, x ≠ 0) :
    stack ⟨a, f, ao, fo, before ++ 0 :: after⟩ = before :=
  StackRecord.stack_prefix before after nonzero

theorem stack_full (a f ao fo : Int) (slots : List Nat)
    (nonzero : ∀ x ∈ slots, x ≠ 0) :
    stack ⟨a, f, ao, fo, slots⟩ = slots :=
  StackRecord.stack_full slots nonzero

end GoLean.Runtime.MemProfileStack
