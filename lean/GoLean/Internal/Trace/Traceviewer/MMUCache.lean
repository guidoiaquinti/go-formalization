namespace GoLean.Internal.Trace.Traceviewer

inductive CacheResult where
  | empty
  | success (token : Nat)
  | error (token : Nat)
  deriving DecidableEq

inductive CacheInit where
  | result (value : CacheResult)
  | panic

abbrev MMUCache := List (Int × CacheResult)

/-- Go 1.27.0, src/internal/trace/traceviewer/mmu.go:92–112.
A completed initialization is cached, including errors. If initialization
panics, sync.Once still completes and the cached fields stay zero. -/
def mmuGet (cache : MMUCache) (flags : Int) (initializer : CacheInit) :
    MMUCache × CacheResult × Bool × Bool :=
  match cache.find? (fun entry => entry.1 == flags) with
  | some entry => (cache, entry.2, false, false)
  | none =>
    match initializer with
    | .result result => ((flags, result) :: cache, result, true, false)
    | .panic => ((flags, .empty) :: cache, .empty, true, true)

theorem mmuGet_cached (cache : MMUCache) (flags : Int) (initializer : CacheInit) (entry : Int × CacheResult)
    (found : cache.find? (fun e => e.1 == flags) = some entry) :
    mmuGet cache flags initializer = (cache, entry.2, false, false) := by
  simp [mmuGet, found]

theorem mmuGet_retryAfterPanic (flags : Int) (initializer : CacheInit) :
    mmuGet (mmuGet [] flags .panic).1 flags initializer =
      ([(flags, .empty)], .empty, false, false) := by
  simp [mmuGet]

end GoLean.Internal.Trace.Traceviewer
