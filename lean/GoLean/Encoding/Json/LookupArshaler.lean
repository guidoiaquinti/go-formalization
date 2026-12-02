namespace GoLean.Encoding.Json

/-- Go 1.27.0 arshal.go:528–539. Models one type's cache entry.
The two wrapper stages and a concurrent winner are supplied. The result
is both the returned arshaler and the cache entry after the call. -/
def lookupArshaler {α : Type} (cached : Option α) (defaultArshaler : α)
    (injectMethods injectTime : α → α) (concurrentWinner : Option α) : α × Option α :=
  match cached with
  | some value => (value, cached)
  | none =>
    let candidate := injectTime (injectMethods defaultArshaler)
    let winner := concurrentWinner.getD candidate
    (winner, some winner)

theorem lookupArshaler_cached {α : Type} (value fallback : α) (methods time : α → α)
    (concurrent : Option α) :
    lookupArshaler (some value) fallback methods time concurrent = (value, some value) := rfl

theorem lookupArshaler_builds {α : Type} (fallback : α) (methods time : α → α) :
    lookupArshaler none fallback methods time none =
      (time (methods fallback), some (time (methods fallback))) := rfl

theorem lookupArshaler_concurrent {α : Type} (winner fallback : α) (methods time : α → α) :
    lookupArshaler none fallback methods time (some winner) = (winner, some winner) := rfl

end GoLean.Encoding.Json
