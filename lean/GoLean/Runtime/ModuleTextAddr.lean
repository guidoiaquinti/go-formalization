namespace GoLean.Runtime.ModuleTextAddr

structure Section where
  start : Nat
  stop : Nat
  base : Nat

private def scan (offset : Nat) (fallback : Nat) : List Section → Nat
  | [] => fallback
  | [last] =>
      if last.start ≤ offset ∧ offset ≤ last.stop then
        last.base + (offset - last.start)
      else fallback
  | sect :: next :: rest =>
      if sect.start ≤ offset ∧ offset < sect.stop then
        sect.base + (offset - sect.start)
      else scan offset fallback (next :: rest)

/-- Native address arithmetic when it fits the native word and result remains in scope. -/
def textAddr (base offset : Nat) (sections : List Section) : Nat :=
  match sections with
  | [] | [_] => base + offset
  | a :: b :: rest => scan offset (base + offset) (a :: b :: rest)

theorem textAddr_contiguous (base offset : Nat) (sect : Section) :
    textAddr base offset [] = base + offset ∧
    textAddr base offset [sect] = base + offset :=
  ⟨rfl, rfl⟩

private theorem scan_skip (offset fallback : Nat) (before : List Section)
    (selected : Section) (after : List Section)
    (miss : ∀ prior ∈ before, ¬ (prior.start ≤ offset ∧ offset < prior.stop)) :
    scan offset fallback (before ++ selected :: after) =
      scan offset fallback (selected :: after) := by
  induction before with
  | nil => rfl
  | cons head tail ih =>
    have headMiss := miss head (by simp)
    have tailMiss : ∀ prior ∈ tail, ¬ (prior.start ≤ offset ∧ offset < prior.stop) := by
      intro prior mem
      exact miss prior (by simp [mem])
    cases tail with
    | nil => simp [scan, headMiss]
    | cons next rest => simpa [scan, headMiss] using ih tailMiss

theorem textAddr_first (base offset : Nat) (before : List Section) (a b : Section)
    (rest : List Section)
    (miss : ∀ prior ∈ before, ¬ (prior.start ≤ offset ∧ offset < prior.stop))
    (starts : a.start ≤ offset) (within : offset < a.stop) :
    textAddr base offset (before ++ a :: b :: rest) = a.base + (offset - a.start) := by
  have found := scan_skip offset (base + offset) before a (b :: rest) miss
  rw [show scan offset (base + offset) (a :: b :: rest) = a.base + (offset - a.start) by
    simp [scan, starts, within]] at found
  cases before with
  | nil => exact found
  | cons head tail => cases tail <;> exact found

theorem textAddr_last (base offset : Nat) (a b : Section) (rest : List Section)
    (miss : ∀ prior ∈ a :: rest, ¬ (prior.start ≤ offset ∧ offset < prior.stop))
    (starts : b.start ≤ offset) (within : offset ≤ b.stop) :
    textAddr base offset ((a :: rest) ++ [b]) = b.base + (offset - b.start) := by
  have found := scan_skip offset (base + offset) (a :: rest) b [] miss
  rw [show scan offset (base + offset) [b] = b.base + (offset - b.start) by
    simp [scan, starts, within]] at found
  cases rest <;> exact found

theorem textAddr_gap (base offset : Nat) (a b : Section) (rest : List Section)
    (miss : ∀ prior ∈ a :: rest, ¬ (prior.start ≤ offset ∧ offset < prior.stop))
    (outside : ¬ (b.start ≤ offset ∧ offset ≤ b.stop)) :
    textAddr base offset ((a :: rest) ++ [b]) = base + offset := by
  have found := scan_skip offset (base + offset) (a :: rest) b [] miss
  rw [show scan offset (base + offset) [b] = base + offset by
    simp [scan, outside]] at found
  cases rest <;> exact found

end GoLean.Runtime.ModuleTextAddr
