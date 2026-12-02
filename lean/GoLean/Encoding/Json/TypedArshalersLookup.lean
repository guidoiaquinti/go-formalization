import GoLean.Encoding.Json.CastMetadata

namespace GoLean.Encoding.Json

structure TypedLookupCandidate where
  target : CastMetadata.Shape
  callback : Nat
  maySkip : Bool

inductive TypedLookupCache where
  | cold
  | missing
  | found (callbacks : List Nat) (fallback : Nat)

private def collectTypedCallbacks (source : CastMetadata.Shape) :
    List TypedLookupCandidate → List Nat
  | [] => []
  | first :: rest =>
    if CastMetadata.castableTo source first.target then
      first.callback :: (if first.maySkip then collectTypedCallbacks source rest else [])
    else collectTypedCallbacks source rest

/-- Go 1.27.0 arshal_funcs.go:114–156. Models one reflection type's
cache entry. A positive entry captures the fallback of its first lookup. -/
def typedArshalersLookup (source : CastMetadata.Shape) (fallback : Nat)
    (candidates : Option (List TypedLookupCandidate)) (cache : TypedLookupCache) :
    List Nat × Nat × Bool × TypedLookupCache :=
  match candidates with
  | none => ([], fallback, false, cache)
  | some candidates =>
    match cache with
    | .missing => ([], fallback, false, .missing)
    | .found callbacks saved => (callbacks, saved, true, cache)
    | .cold =>
      match collectTypedCallbacks source candidates with
      | [] => ([], fallback, false, .missing)
      | callbacks => (callbacks, fallback, true, .found callbacks fallback)

/-- Each callback yields success, failure, or unsupported. The returned trace
contains the invoked callback IDs, including the fallback if reached. -/
def invokeTypedCallbacks (result : Nat → Option Bool) (fallback : Nat) :
    List Nat → List Nat × Bool
  | [] => ([fallback], true)
  | callback :: rest =>
    match result callback with
    | some status => ([callback], status)
    | none =>
      let (trace, status) := invokeTypedCallbacks result fallback rest
      (callback :: trace, status)

theorem typedArshalersLookup_cachedFallback (source : CastMetadata.Shape)
    (fresh saved : Nat) (candidates : List TypedLookupCandidate) (callbacks : List Nat) :
    typedArshalersLookup source fresh (some candidates) (.found callbacks saved) =
      (callbacks, saved, true, .found callbacks saved) := rfl

theorem typedArshalersLookup_missingFallback (source : CastMetadata.Shape)
    (fallback : Nat) (candidates : List TypedLookupCandidate) :
    typedArshalersLookup source fallback (some candidates) .missing =
      ([], fallback, false, .missing) := rfl

end GoLean.Encoding.Json
