namespace GoLean.Go.Types.UnderlyingSequence

structure TermView where
  original : Nat
  unaliased : Nat
  underlying : Nat
  tilde : Bool

inductive Source where
  | ordinary (original underlying : Nat)
  | parameter (terms : List TermView)

abbrev Pair := Option Nat × Option Nat

private def pairs : Source → List Pair
  | .ordinary original underlying => [(some original, some underlying)]
  | .parameter [] => [(none, none)]
  | .parameter terms =>
    terms.map fun t => (some t.original, some (if t.tilde then t.unaliased else t.underlying))

private def stopOnFalse {State : Type} (yield : Pair → State → Bool × State) :
    List Pair → State → Bool × State
  | [], state => (true, state)
  | pair :: rest, state =>
    let (keepGoing, next) := yield pair state
    if keepGoing then stopOnFalse yield rest next else (false, next)

def all {State : Type} (source : Source) (yield : Pair → State → Bool × State)
    (state : State) : Bool × State :=
  stopOnFalse yield (pairs source) state

def underIs {State : Type} (source : Source) (yield : Option Nat → State → Bool × State)
    (state : State) : Bool × State :=
  all source (fun pair => yield pair.2) state

/-- Each invocation reads the current type view, as the Go iterator closure
    captures the type object and obtains its terms when called. -/
def typeSet {State : Type} (current : State → Source) (yield : Pair → State → Bool × State)
    (state : State) : State :=
  (all (current state) yield state).2

inductive NilKind where
  | unsafePointer | reference | ordinaryInterface | other

def hasNil (source : Source) (classify : Nat → NilKind) : Bool :=
  let check := fun ty =>
    match classify ty with
    | .unsafePointer | .reference | .ordinaryInterface => true
    | .other => false
  match source with
  | .ordinary _ underlying => check underlying
  | .parameter _ =>
    (underIs source (fun ty () => ((ty.map check).getD false, ())) ()).1

theorem all_noTerms {State : Type} (yield : Pair → State → Bool × State) (s : State) :
    all (.parameter []) yield s = yield (none, none) s := by
  cases h : yield (none, none) s with
  | mk b s' => cases b <;> simp [all, pairs, stopOnFalse, h]

theorem underIs_ordinary {State : Type} (yield : Option Nat → State → Bool × State)
    (s : State) (id u : Nat) :
    underIs (.ordinary id u) yield s = yield (some u) s := by
  cases h : yield (some u) s with
  | mk b s' => cases b <;> simp [underIs, all, pairs, stopOnFalse, h]

theorem typeSet_usesCurrent {State : Type} (current : State → Source)
    (yield : Pair → State → Bool × State) (s : State) :
    typeSet current yield s = (all (current s) yield s).2 := rfl

theorem hasNil_noTerms (classify : Nat → NilKind) :
    hasNil (.parameter []) classify = false := rfl

end GoLean.Go.Types.UnderlyingSequence
