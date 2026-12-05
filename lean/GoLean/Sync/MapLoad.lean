namespace GoLean.Sync

/-- Go 1.27.0 sync/map.go:44–49. The association list contains the
current bindings with unique keys. A stored nil value remains present. -/
def mapLoad [BEq κ] (key : κ) : List (κ × υ) → Option υ
  | [] => none
  | (stored, value) :: rest => if stored == key then some value else mapLoad key rest

theorem mapLoad_empty [BEq κ] (key : κ) :
    mapLoad (υ := υ) key [] = none := rfl

theorem mapLoad_matching [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (rest : List (κ × υ)) : mapLoad key ((key, value) :: rest) = some value := by
  simp [mapLoad]

/-- Go 1.27.0 sync/map.go:51–54. Store inserts or replaces one binding. -/
def mapStore [BEq κ] (key : κ) (value : υ) : List (κ × υ) → List (κ × υ)
  | [] => [(key, value)]
  | (stored, previous) :: rest =>
    if stored == key then (key, value) :: rest
    else (stored, previous) :: mapStore key value rest

theorem mapStore_load [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) : mapLoad key (mapStore key value entries) = some value := by
  induction entries with
  | nil => simp [mapStore, mapLoad]
  | cons entry rest ih =>
    obtain ⟨stored, previous⟩ := entry
    by_cases h : stored == key <;> simp [mapStore, mapLoad, h, ih]

/-- Go 1.27.0 sync/map.go:80–84. A swap returns the old binding and
publishes the new one. Option distinguishes absence from a stored nil value. -/
def mapSwap [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    Option υ × List (κ × υ) :=
  (mapLoad key entries, mapStore key value entries)

theorem mapSwap_previous [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    (mapSwap key value entries).1 = mapLoad key entries := rfl

theorem mapSwap_updated [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) :
    mapLoad key (mapSwap key value entries).2 = some value :=
  mapStore_load key value entries

/-- Go 1.27.0 sync/map.go:61–66. Prefer the existing binding, even if nil. -/
def mapLoadOrStore [BEq κ] (key : κ) (value : υ) (entries : List (κ × υ)) :
    υ × Bool × List (κ × υ) :=
  match mapLoad key entries with
  | some existing => (existing, true, entries)
  | none => (value, false, mapStore key value entries)

theorem mapLoadOrStore_present [BEq κ] (key : κ) (value existing : υ)
    (entries : List (κ × υ)) (h : mapLoad key entries = some existing) :
    mapLoadOrStore key value entries = (existing, true, entries) := by
  simp [mapLoadOrStore, h]

theorem mapLoadOrStore_missing [BEq κ] [LawfulBEq κ] (key : κ) (value : υ)
    (entries : List (κ × υ)) (h : mapLoad key entries = none) :
    (mapLoadOrStore key value entries).1 = value ∧
    (mapLoadOrStore key value entries).2.1 = false ∧
    mapLoad key (mapLoadOrStore key value entries).2.2 = some value := by
  simp [mapLoadOrStore, h, mapStore_load]

/-- Go 1.27.0 sync/map.go:68–72. Returns the old binding and removes the key. -/
def mapLoadAndDelete [BEq κ] (key : κ) (entries : List (κ × υ)) :
    Option υ × List (κ × υ) :=
  (mapLoad key entries, entries.filter (fun entry => !(entry.1 == key)))

theorem mapLoadAndDelete_previous [BEq κ] (key : κ) (entries : List (κ × υ)) :
    (mapLoadAndDelete key entries).1 = mapLoad key entries := rfl

theorem mapLoadAndDelete_missing [BEq κ] (key : κ) (entries : List (κ × υ)) :
    mapLoad key (mapLoadAndDelete key entries).2 = none := by
  simp only [mapLoadAndDelete]
  induction entries with
  | nil => rfl
  | cons entry rest ih =>
    obtain ⟨stored, value⟩ := entry
    by_cases h : stored == key <;> simp [mapLoad, h, ih]

/-- Go 1.27.0 sync/map.go:74–78. Deletion returns no old value. -/
def mapDelete [BEq κ] (key : κ) (entries : List (κ × υ)) : List (κ × υ) :=
  entries.filter (fun entry => !(entry.1 == key))

theorem mapDelete_missing [BEq κ] (key : κ) (entries : List (κ × υ)) :
    mapLoad key (mapDelete key entries) = none :=
  mapLoadAndDelete_missing key entries

theorem mapDelete_absent [BEq κ] (key : κ) (entries : List (κ × υ))
    (h : mapLoad key entries = none) : mapDelete key entries = entries := by
  induction entries with
  | nil => rfl
  | cons entry rest ih =>
    obtain ⟨stored, value⟩ := entry
    by_cases same : stored == key
    · simp [mapLoad, same] at h
    · have hrest : mapLoad key rest = none := by simpa [mapLoad, same] using h
      simpa [mapDelete, same] using congrArg (List.cons (stored, value)) (ih hrest)

/-- Go 1.27.0 sync/map.go:93–100. A missing key never matches. -/
def mapCompareAndDelete [BEq κ] [BEq υ] (key : κ) (old : υ)
    (entries : List (κ × υ)) : Bool × List (κ × υ) :=
  match mapLoad key entries with
  | none => (false, entries)
  | some value => if value == old then (true, mapDelete key entries) else (false, entries)

theorem mapCompareAndDelete_absent [BEq κ] [BEq υ] (key : κ) (old : υ)
    (entries : List (κ × υ)) (h : mapLoad key entries = none) :
    mapCompareAndDelete key old entries = (false, entries) := by
  simp [mapCompareAndDelete, h]

theorem mapCompareAndDelete_match [BEq κ] [BEq υ] [LawfulBEq υ] (key : κ) (old : υ)
    (entries : List (κ × υ)) (h : mapLoad key entries = some old) :
    mapCompareAndDelete key old entries = (true, mapDelete key entries) := by
  simp [mapCompareAndDelete, h]

/-- Go 1.27.0 sync/map.go:86–91. Replace only a present matching value. -/
def mapCompareAndSwap [BEq κ] [BEq υ] (key : κ) (old new : υ)
    (entries : List (κ × υ)) : Bool × List (κ × υ) :=
  match mapLoad key entries with
  | none => (false, entries)
  | some value => if value == old then (true, mapStore key new entries) else (false, entries)

theorem mapCompareAndSwap_absent [BEq κ] [BEq υ] (key : κ) (old new : υ)
    (entries : List (κ × υ)) (h : mapLoad key entries = none) :
    mapCompareAndSwap key old new entries = (false, entries) := by
  simp [mapCompareAndSwap, h]

theorem mapCompareAndSwap_match [BEq κ] [LawfulBEq κ] [BEq υ] [LawfulBEq υ]
    (key : κ) (old new : υ) (entries : List (κ × υ)) (h : mapLoad key entries = some old) :
    (mapCompareAndSwap key old new entries).1 = true ∧
    mapLoad key (mapCompareAndSwap key old new entries).2 = some new := by
  simp [mapCompareAndSwap, h, mapStore_load]

end GoLean.Sync
