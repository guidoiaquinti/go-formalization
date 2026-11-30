namespace GoLean.Go.Types.AliasResolution

/-- Each finite alias node includes its RHS and optional cached actual type. -/
inductive Link where
  | nilType
  | basic (identity : Nat)
  | named (identity : Nat)
  | typedNilAlias
  | typedNilNamed
  | alias (identity : Nat) (rhs : Link) (actual : Option Link)

def Link.identity : Link → Nat
  | .nilType => 0
  | .basic id | .named id | .alias id _ _ => id
  | .typedNilAlias => 3
  | .typedNilNamed => 4

private def followRhs : Link → Link
  | .alias _ rhs _ => followRhs rhs
  | t => t

/-- Private unalias starts from the root cache. Deeper nodes are followed
    by RHS without loading their caches. Nil does not fill the cache. -/
def resolveAlias (rhs : Link) (actual : Option Link) : Link × Option Link :=
  match actual with
  | some terminal => (terminal, actual)
  | none =>
    match followRhs rhs with
    | .nilType => (.nilType, none)
    | terminal => (terminal, some terminal)

def unalias (t : Link) : Link × Option Link :=
  match t with
  | .alias _ rhs cache => resolveAlias rhs cache
  | other => (other, none)

def asNamed (t : Link) : Option Nat :=
  match (unalias t).1 with
  | .named id => some id
  | _ => none

def cleanup (rhs : Link) (actual : Option Link) : Option Link :=
  (resolveAlias rhs actual).2

structure Created where
  object : Nat
  origin : Nat
  rhs : Link
  actual : Option Link
  linkedType : Nat

/-- The public constructor initializes the original alias and eagerly runs cleanup. -/
def newAlias (object identity : Nat) (rhs : Link) (prior : Option Nat) : Created :=
  ⟨object, identity, rhs, cleanup rhs none, prior.getD identity⟩

theorem resolve_root_cache (rhs actual : Link) :
    resolveAlias rhs (some actual) = (actual, some actual) := rfl

theorem resolve_ignores_nested_cache (rhs : Link) (stale : Option Link) :
    resolveAlias (.alias 90 rhs stale) none = resolveAlias rhs none := rfl

theorem unalias_typed_nil : unalias .typedNilAlias = (.typedNilAlias, none) := rfl

theorem unalias_named (id : Nat) : unalias (.named id) = (.named id, none) := rfl

theorem asNamed_chain (id : Nat) :
    asNamed (.alias 90 (.named id) none) = some id := rfl

theorem cleanup_incomplete : cleanup .nilType none = none := rfl

theorem cleanup_caches (id : Nat) : cleanup (.basic id) none = some (.basic id) := rfl

theorem newAlias_links (obj id : Nat) (rhs : Link) :
    (newAlias obj id rhs none).linkedType = id := rfl

theorem newAlias_cached (obj id terminal : Nat) (prior : Option Nat) :
    (newAlias obj id (.basic terminal) prior).actual = some (.basic terminal) := rfl

end GoLean.Go.Types.AliasResolution
