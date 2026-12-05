namespace GoLean.Sync

/-- Go 1.27.0 src/sync/pool.go:258–279. Each cache value represents its
pointer and size together. Old registration clears the victim first,
then primary registration moves the local cache into the victim slot. -/
def poolCleanup (old current : Bool) (localCache victim : Option α) :
    Option α × Option α × Bool × Bool :=
  let victimAfterDrop := if old then none else victim
  if current then (none, localCache, true, false)
  else (localCache, victimAfterDrop, false, false)

theorem poolCleanup_promote (old : Bool) (localCache victim : Option α) :
    poolCleanup old true localCache victim = (none, localCache, true, false) := rfl

theorem poolCleanup_expire (localCache victim : Option α) :
    poolCleanup true false localCache victim = (localCache, none, false, false) := rfl

theorem poolCleanup_unregistered (localCache victim : Option α) :
    poolCleanup false false localCache victim = (localCache, victim, false, false) := rfl

/-- Go 1.27.0 src/sync/pool.go:307 and src/runtime/mgc.go:2166–2168. -/
def registerPoolCleanup (_previous callback : Option α) : Option α :=
  callback

theorem registerPoolCleanup_replaces (previous callback : Option α) :
    registerPoolCleanup previous callback = callback := rfl

/-- Go 1.27.0 src/sync/pool.go:297–299 and runtime/mgc.go.
The initializer replaces the runtime cleanup slot with poolCleanup. -/
def poolInit (previous : Option (Bool → Bool → Option α → Option α →
    Option α × Option α × Bool × Bool)) :
    Option (Bool → Bool → Option α → Option α → Option α × Option α × Bool × Bool) :=
  registerPoolCleanup previous (some poolCleanup)

theorem poolInit_registers (previous : Option (Bool → Bool → Option α → Option α →
    Option α × Option α × Bool × Bool)) :
    poolInit previous = some poolCleanup := rfl

end GoLean.Sync
