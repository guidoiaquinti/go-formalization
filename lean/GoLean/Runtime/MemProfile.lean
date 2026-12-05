namespace GoLean.Runtime.MemProfile

/-- Stable allocation site snapshot, Go 1.27.0 runtime/mprof.go:926–998.
The count gate is applied after filtering already collected active buckets. -/
structure Site where
  allocBytes : Int
  freeBytes : Int
  allocObjects : Nat
  freeObjects : Nat
  slots : List Nat
  deriving DecidableEq

def memProfile (inuseZero : Bool) (capacity : Nat) (active : List Site) :
    Nat × Bool × List Site :=
  let visible := if inuseZero then active else active.filter (fun site => site.allocObjects != site.freeObjects)
  if visible.length ≤ capacity then (visible.length, true, visible) else (visible.length, false, [])

theorem memProfile_all (active : List Site) (capacity : Nat) (fits : active.length ≤ capacity) :
    memProfile true capacity active = (active.length, true, active) := by
  simp [memProfile, fits]

theorem memProfile_live (active : List Site) (capacity : Nat)
    (fits : (active.filter (fun site => site.allocObjects != site.freeObjects)).length ≤ capacity) :
    memProfile false capacity active =
      ((active.filter (fun site => site.allocObjects != site.freeObjects)).length,
        true, active.filter (fun site => site.allocObjects != site.freeObjects)) := by
  simp [memProfile, fits]

theorem memProfile_short (active : List Site) (capacity : Nat) (short : capacity < active.length) :
    memProfile true capacity active = (active.length, false, []) := by
  simp [memProfile, show ¬ active.length ≤ capacity from Nat.not_le.mpr short]

theorem memProfile_filtered_short (active : List Site) (capacity : Nat)
    (short : capacity < (active.filter (fun site => site.allocObjects != site.freeObjects)).length) :
    memProfile false capacity active =
      ((active.filter (fun site => site.allocObjects != site.freeObjects)).length, false, []) := by
  simp [memProfile, show ¬ (active.filter (fun site => site.allocObjects != site.freeObjects)).length ≤ capacity
    from Nat.not_le.mpr short]

end GoLean.Runtime.MemProfile
