namespace GoLean.Internal.Coverage.CounterAlloc

structure Allocation where
  length : Nat
  capacity : Nat
  remaining : Nat
  fresh : Bool

/-- Go 1.27.0 internal/coverage/calloc/batchcounteralloc.go:17–29.
Project the pool suffix and the returned prefix of that same backing array. -/
def allocateCounters (available : Nat) (requested : Int) : Option Allocation :=
  if requested < 0 then none
  else
    let amount := requested.toNat
    let fresh := amount > available
    let capacity := if fresh then max 8192 amount else available
    some ⟨amount,capacity,capacity-amount,fresh⟩

theorem allocateCounters_reuse (available amount : Nat) (fits : amount ≤ available) :
    allocateCounters available (Int.ofNat amount) =
      some ⟨amount,available,available-amount,false⟩ := by
  simp [allocateCounters, Nat.not_lt.mpr fits]

theorem allocateCounters_grow (available amount : Nat) (short : available < amount) :
    allocateCounters available (Int.ofNat amount) =
      some ⟨amount,max 8192 amount,max 8192 amount-amount,true⟩ := by
  simp [allocateCounters, short]

theorem allocateCounters_negative (available : Nat) (requested : Int) (negative : requested < 0) :
    allocateCounters available requested = none := by
  simp [allocateCounters, negative]

end GoLean.Internal.Coverage.CounterAlloc
