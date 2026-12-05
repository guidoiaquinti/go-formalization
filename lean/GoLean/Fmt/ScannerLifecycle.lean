namespace GoLean.Fmt

structure ScanSave where
  valid : Bool
  newlineSpace : Bool
  newlineEnd : Bool
  argumentLimit : Int
  limit : Int
  width : Int

structure ScanLifecycle where
  save : ScanSave
  count : Int
  eof : Bool
  reader : Nat
  length : Nat
  capacity : Nat

/-- Go 1.27.0 fmt/scan.go:383–400. Reader kind 1 denotes direct
RuneScanner use and kind 2 denotes the byte-reader adapter. -/
def newScanState (cached : ScanLifecycle) (space ends direct : Bool) : ScanLifecycle :=
  { cached with
    save := ⟨true, space, ends, 2^30, 2^30, 2^30⟩
    count := 0
    eof := false
    reader := if direct then 1 else 2 }

/-- Go 1.27.0 fmt/scan.go:402–414. Returns the visible state before
the pool can reuse it. -/
def freeScanState (state : ScanLifecycle) (old : ScanSave) : ScanLifecycle :=
  if old.valid then { state with save := old }
  else if state.capacity > 1024 then state
  else { state with reader := 0, length := 0 }

theorem newScanState_resets_count (cached : ScanLifecycle) (space ends direct : Bool) :
    (newScanState cached space ends direct).count = 0 ∧
    (newScanState cached space ends direct).eof = false := ⟨rfl, rfl⟩

theorem freeScanState_drops_reader (state : ScanLifecycle) (old : ScanSave)
    (fresh : old.valid = false) (small : state.capacity ≤ 1024) :
    (freeScanState state old).reader = 0 ∧ (freeScanState state old).length = 0 := by
  simp [freeScanState, fresh, Nat.not_lt_of_ge small]

end GoLean.Fmt
