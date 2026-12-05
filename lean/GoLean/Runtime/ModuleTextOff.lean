import GoLean.Runtime.ModuleTextAddr

namespace GoLean.Runtime.ModuleTextOff

open GoLean.Runtime.ModuleTextAddr (Section)

private def fallback (base pc : Nat) : Nat :=
  ((pc : Int) - base) % (2 ^ 32) |>.toNat

private def limit (sect : Section) : Nat :=
  sect.base + (sect.stop - sect.start)

private def relocated (pc : Nat) (sect : Section) : Nat :=
  (pc - sect.base + sect.start) % 2 ^ 32

private def scan (base pc : Nat) : List Section → Option Nat
  | [] => some (fallback base pc)
  | [last] =>
    if pc < last.base then none
    else if pc ≤ limit last then some (relocated pc last)
    else some (fallback base pc)
  | head :: next :: rest =>
    if pc < head.base then none
    else if pc < limit head then some (relocated pc head)
    else scan base pc (next :: rest)

/-- Native reverse text mapping, with uint32 truncation of the returned offset. -/
def textOff (base pc : Nat) (sections : List Section) : Option Nat :=
  match sections with
  | [] | [_] => some (fallback base pc)
  | a :: b :: rest => scan base pc (a :: b :: rest)

theorem textOff_contiguous (base pc : Nat) (sect : Section) :
    textOff base pc [] = some (((pc : Int) - base) % (2 ^ 32)).toNat ∧
    textOff base pc [sect] = some (((pc : Int) - base) % (2 ^ 32)).toNat :=
  ⟨rfl, rfl⟩

private theorem scan_skip (base pc : Nat) (before : List Section) (current : Section)
    (after : List Section) (past : ∀ s ∈ before, s.base ≤ pc ∧ s.base + (s.stop - s.start) ≤ pc) :
    scan base pc (before ++ current :: after) = scan base pc (current :: after) := by
  induction before with
  | nil => rfl
  | cons head tail ih =>
    have bounds := past head (by simp)
    have tailPast : ∀ s ∈ tail, s.base ≤ pc ∧ s.base + (s.stop - s.start) ≤ pc := by
      intro s mem
      exact past s (by simp [mem])
    cases tail with
    | nil => simp [scan, limit, Nat.not_lt_of_ge bounds.1, Nat.not_lt_of_ge bounds.2]
    | cons next rest =>
      simpa [scan, limit, Nat.not_lt_of_ge bounds.1, Nat.not_lt_of_ge bounds.2] using ih tailPast

theorem textOff_section (base pc : Nat) (before : List Section) (current next : Section)
    (rest : List Section) (past : ∀ s ∈ before, s.base ≤ pc ∧ s.base + (s.stop - s.start) ≤ pc)
    (low : current.base ≤ pc) (high : pc < current.base + (current.stop - current.start)) :
    textOff base pc (before ++ current :: next :: rest) =
      some ((pc - current.base + current.start) % 2 ^ 32) := by
  have found := scan_skip base pc before current (next :: rest) past
  rw [show scan base pc (current :: next :: rest) =
      some ((pc - current.base + current.start) % 2 ^ 32) by
    simp [scan, relocated, limit, Nat.not_lt_of_ge low, high]] at found
  cases before with
  | nil => exact found
  | cons head tail => cases tail <;> exact found

theorem textOff_last (base pc : Nat) (head last : Section) (rest : List Section)
    (past : ∀ s ∈ head :: rest, s.base ≤ pc ∧ s.base + (s.stop - s.start) ≤ pc)
    (low : last.base ≤ pc) (high : pc ≤ last.base + (last.stop - last.start)) :
    textOff base pc ((head :: rest) ++ [last]) =
      some ((pc - last.base + last.start) % 2 ^ 32) := by
  have found := scan_skip base pc (head :: rest) last [] past
  rw [show scan base pc [last] = some ((pc - last.base + last.start) % 2 ^ 32) by
    simp [scan, relocated, limit, Nat.not_lt_of_ge low, high]] at found
  cases rest <;> exact found

theorem textOff_gap (base pc : Nat) (before : List Section) (current : Section)
    (after : List Section) (past : ∀ s ∈ before, s.base ≤ pc ∧ s.base + (s.stop - s.start) ≤ pc)
    (multiple : 2 ≤ (before ++ current :: after).length) (gap : pc < current.base) :
    textOff base pc (before ++ current :: after) = none := by
  have found := scan_skip base pc before current after past
  have failed : scan base pc (current :: after) = none := by
    cases after <;> simp [scan, gap]
  rw [failed] at found
  cases before with
  | nil => cases after with
    | nil => simp at multiple
    | cons next rest => exact found
  | cons head tail => cases tail <;> exact found

theorem textOff_after_last (base pc : Nat) (head last : Section) (rest : List Section)
    (past : ∀ s ∈ head :: rest, s.base ≤ pc ∧ s.base + (s.stop - s.start) ≤ pc)
    (low : last.base ≤ pc) (after : last.base + (last.stop - last.start) < pc) :
    textOff base pc ((head :: rest) ++ [last]) = some (((pc : Int) - base) % (2 ^ 32)).toNat := by
  have found := scan_skip base pc (head :: rest) last [] past
  rw [show scan base pc [last] = some (((pc : Int) - base) % (2 ^ 32)).toNat by
    simp [scan, fallback, limit, Nat.not_lt_of_ge low, Nat.not_le_of_lt after]] at found
  cases rest <;> exact found

end GoLean.Runtime.ModuleTextOff
