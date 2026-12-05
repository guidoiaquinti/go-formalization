namespace GoLean.Runtime.FindModuleData

structure Module where
  low : Nat
  high : Nat
  identity : Nat

def contains (pc : Nat) (m : Module) : Prop :=
  m.low ≤ pc ∧ pc < m.high

instance (pc : Nat) (m : Module) : Decidable (contains pc m) :=
  inferInstanceAs (Decidable (_ ∧ _))

/-- The scan follows linked module order and returns the first containing interval. -/
def findModule (pc : Nat) : List Module → Option Nat
  | [] => none
  | m :: rest => if contains pc m then some m.identity else findModule pc rest

theorem findModule_missing (pc : Nat) (modules : List Module)
    (miss : ∀ m ∈ modules, ¬ (m.low ≤ pc ∧ pc < m.high)) :
    findModule pc modules = none := by
  induction modules with
  | nil => rfl
  | cons m rest ih =>
    have head := miss m (by simp)
    have tail : ∀ other ∈ rest, ¬ (other.low ≤ pc ∧ pc < other.high) := by
      intro other mem
      exact miss other (by simp [mem])
    simp [findModule, contains, head, ih tail]

theorem findModule_first (pc : Nat) (before after : List Module) (m : Module)
    (miss : ∀ prior ∈ before, ¬ (prior.low ≤ pc ∧ pc < prior.high))
    (hit : m.low ≤ pc ∧ pc < m.high) :
    findModule pc (before ++ m :: after) = some m.identity := by
  induction before with
  | nil => simp [findModule, contains, hit]
  | cons prior rest ih =>
    have head := miss prior (by simp)
    have tail : ∀ other ∈ rest, ¬ (other.low ≤ pc ∧ pc < other.high) := by
      intro other mem
      exact miss other (by simp [mem])
    simp [findModule, contains, head, ih tail]

end GoLean.Runtime.FindModuleData
