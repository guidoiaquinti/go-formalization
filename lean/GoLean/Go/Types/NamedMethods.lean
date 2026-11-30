import GoLean.Go.Types.ObjectID

namespace GoLean.Go.Types.NamedMethods

open GoLean.Go.Types.ObjectID

structure Method where
  identity : Nat
  obj : Object

private def findName (query : Bytes) (fold : Bool) : List Method → Nat → Option Nat
  | [], _ => none
  | m :: ms, i =>
    let name := m.obj.name
    if (if fold then GoLean.Strings.equalFold name query else name == query) then some i
    else findName query fold ms (i + 1)

/-- Direct name lookup on the ordinary method list. -/
def methodIndex (ms : List Method) (query : Bytes) (fold : Bool) : Option Nat :=
  if query == [95] then none else findName query fold ms 0

/-- On rejection the Go assertion occurs before mutation. -/
def addMethod (pkg : PackagePath) (instantiated : Bool) (ms : List Method) (m : Method) :
    Option (List Method) :=
  if !samePkg pkg m.obj.package || instantiated then none
  else if (methodIndex ms m.obj.name false).isSome then some ms
  else some (ms ++ [m])

/-- The native callback records each method before rejecting at index stop. -/
def methods (ms : List Method) (stop : Nat) : List Method := ms.take (stop + 1)

theorem methodIndex_blank (ms : List Method) (fold : Bool) :
    methodIndex ms [95] fold = none := rfl

theorem addMethod_instance (pkg : PackagePath) (ms : List Method) (m : Method) :
    addMethod pkg true ms m = none := by simp [addMethod]

theorem addMethod_blank (pkg : PackagePath) (ms : List Method) (m : Method)
    (same : samePkg pkg m.obj.package = true) (blank : m.obj.name = [95]) :
    addMethod pkg false ms m = some (ms ++ [m]) := by
  simp [addMethod, same, blank, methodIndex_blank]

theorem methods_first (m : Method) (ms : List Method) : methods (m :: ms) 0 = [m] := rfl

/-- The constructed generic signature family, with scalar, slice and fixed
    parameter/result shapes and an optional pointer receiver. -/
inductive Shape where
  | scalar | slice | fixedBool

structure OriginMethod where
  shape : Shape
  pointerReceiver : Bool

structure ExpandedMethod where
  identity : Nat
  parameterType : Nat
  pointerReceiver : Bool

structure InstanceState where
  slots : Array (Option ExpandedMethod) := #[]
  expanded : Nat := 0
  hasContext : Bool := false
  complete : Bool := false

/-- type identities are observed through our fixture's type tokens.
    Parameter and result have the same projected type in this family. -/
private def project (origin : OriginMethod) (i arg : Nat) : ExpandedMethod :=
  ⟨i+11, match origin.shape with
    | .scalar => arg
    | .slice => arg+16
    | .fixedBool => 4, origin.pointerReceiver⟩

/-- go/types/named.go:433–463. The first selection allocates the slots.
    A missing method is substituted once; later reads use the same slot. -/
def instanceMethod (orig : Array OriginMethod) (arg i : Nat) (state : InstanceState) :
    Option (ExpandedMethod × InstanceState) := do
  let original ← orig[i]?
  let slots := if state.slots.size == orig.size then state.slots else Array.replicate orig.size none
  if let some method := slots[i]?.join then
    return (method, state)
  let method := project original i arg
  let expanded := state.expanded + 1
  let complete := expanded == orig.size
  return (method, ⟨slots.set! i (some method), expanded, !complete, complete⟩)

private def collect (orig : Array OriginMethod) (arg : Nat) :
    List Nat → InstanceState → List ExpandedMethod × InstanceState
  | [], state => ([], state)
  | i :: rest, state =>
    match instanceMethod orig arg i state with
    | none => ([], state)
    | some (method, next) =>
      let (more, final) := collect orig arg rest next
      (method :: more, final)

inductive IterationInput where
  | ordinary (methods : List Method)
  | instantiated (orig : Array OriginMethod) (arg : Nat) (state : InstanceState)

inductive Iteration where
  | ordinary (methods : List Method)
  | instantiated (methods : List ExpandedMethod) (state : InstanceState)

/-- Iteration invokes Method only at visited indices so early exit preserves
    unexpanded slots and their instance context. -/
def iterateMethods (input : IterationInput) (stop : Nat) : Iteration :=
  match input with
  | .ordinary ms => .ordinary (methods ms stop)
  | .instantiated orig arg state =>
    let (visited, next) := collect orig arg ((List.range orig.size).take (stop+1)) state
    .instantiated visited next

theorem instanceMethod_cached (orig : Array OriginMethod) (arg i : Nat)
    (state : InstanceState) (o : OriginMethod) (m : ExpandedMethod)
    (index : orig[i]? = some o) (size : state.slots.size = orig.size)
    (cache : state.slots[i]? = some (some m)) :
    instanceMethod orig arg i state = some (m, state) := by
  simp [instanceMethod, index, size, cache, Option.bind]

theorem iterateMethods_ordinary (m : Method) (ms : List Method) :
    iterateMethods (.ordinary (m :: ms)) 0 = .ordinary [m] := rfl

theorem iterateMethods_early_instance (arg : Nat) :
    match iterateMethods (.instantiated #[⟨.scalar, false⟩, ⟨.slice, true⟩] arg {}) 0 with
    | .ordinary _ => False
    | .instantiated visited state => visited.length = 1 ∧ state.expanded = 1 ∧ state.hasContext = true ∧ state.complete = false := by
  exact ⟨rfl, rfl, rfl, rfl⟩

end GoLean.Go.Types.NamedMethods
