namespace GoLean.Net.Http.Trace

structure Callback where
  id : Nat
  result : Int
  panics : Bool

structure Invocation where
  calls : List Nat
  result : Option Int
  panicked : Bool

def composeHooks (fresh old : Option Callback) : List Callback :=
  fresh.toList ++ old.toList

def compose0to0 := composeHooks
def compose1to0 := composeHooks
def compose2to0 := composeHooks
def compose2to1 := composeHooks
def compose3to0 := composeHooks

def composeTrace (fresh : List (Option Callback)) (old : Option (List (Option Callback))) :
    List (List Callback) :=
  match old with
  | none => fresh.map Option.toList
  | some old => List.zipWith composeHooks fresh old

def invoke (hasResult : Bool) : List Callback → Invocation
  | [] => ⟨[], none, false⟩
  | first :: rest =>
    if first.panics then ⟨[first.id], none, true⟩
    else if rest.isEmpty then ⟨[first.id], if hasResult then some first.result else none, false⟩
    else
      let tail := invoke hasResult rest
      { tail with calls := first.id :: tail.calls }

theorem compose0to0_order (a b : Callback) : compose0to0 (some a) (some b) = [a,b] := rfl
theorem compose1to0_order (a b : Callback) : compose1to0 (some a) (some b) = [a,b] := rfl
theorem compose2to0_order (a b : Callback) : compose2to0 (some a) (some b) = [a,b] := rfl
theorem compose2to1_order (a b : Callback) : compose2to1 (some a) (some b) = [a,b] := rfl
theorem compose3to0_order (a b : Callback) : compose3to0 (some a) (some b) = [a,b] := rfl
theorem composeTrace_nil (fresh : List (Option Callback)) :
    composeTrace fresh none = fresh.map Option.toList := rfl

end GoLean.Net.Http.Trace
