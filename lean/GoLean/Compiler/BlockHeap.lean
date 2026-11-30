namespace GoLean.Compiler.BlockHeap

structure HeapView where
  values : List Nat
  depths : List Int
  capacity : Nat

def heapLen (h : HeapView) : Nat := h.values.length

def heapLess (h : HeapView) (left right : Nat) : Option Bool := do
  let a ← h.values[left]?
  let b ← h.values[right]?
  let p ← h.depths[a % 4]?
  let q ← h.depths[b % 4]?
  some (p > q)

def heapSwap (h : HeapView) (left right : Nat) : Option (List Nat) := do
  let a ← h.values[left]?
  let b ← h.values[right]?
  some ((h.values.set left b).set right a)

def heapPush (h : HeapView) (value : Nat) : List Nat × Bool :=
  (h.values ++ [value], h.values.length < h.capacity)

def heapPop (h : HeapView) : Option (Nat × List Nat) :=
  h.values.getLast?.map fun last => (last,h.values.dropLast)

private def sample : HeapView := ⟨[0,1], [14,10,0,0], 3⟩

theorem heapLen_length (h : HeapView) : heapLen h = h.values.length := rfl
theorem heapLess_depth : heapLess sample 0 1 = some true := rfl
theorem heapSwap_exchange : heapSwap sample 0 1 = some [1,0] := rfl
theorem heapPush_spare : heapPush sample 7 = ([0,1,7],true) := rfl
theorem heapPop_last : heapPop sample = some (1,[0]) := rfl

end GoLean.Compiler.BlockHeap
