namespace GoLean.Go.Types.NodeQueueLen

/-- A projected slice header. Backing storage and graph nodes are irrelevant
    to Len, but the live slot count and capacity are distinct. -/
structure Queue where
  live : Nat
  capacity : Nat

def len (queue : Queue) : Nat := queue.live

theorem len_exact (queue : Queue) : len queue = queue.live := rfl

theorem after_pop (n capacity : Nat) :
    len ⟨n + 1, capacity⟩ = len ⟨n, capacity⟩ + 1 := rfl

end GoLean.Go.Types.NodeQueueLen
