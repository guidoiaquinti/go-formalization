import Init.Data.BitVec.Basic

namespace GoLean.Go.Build.Constraint

/-- Go 1.27.0 go/build/constraint/expr.go:47–49. A present tag
is passed verbatim to the callback. A missing receiver or callback panics. -/
def tagEval (tag : Option (List (BitVec 8)))
    (callback : Option (List (BitVec 8) → Except Unit Bool)) : Except Unit Bool :=
  match tag, callback with
  | some bytes, some ok => ok bytes
  | _, _ => .error ()

theorem tagEval_forwards (tag : List (BitVec 8)) (ok : List (BitVec 8) → Except Unit Bool) :
    tagEval (some tag) (some ok) = ok tag := rfl

theorem tagEval_nilReceiver (ok : Option (List (BitVec 8) → Except Unit Bool)) :
    tagEval none ok = .error () := by cases ok <;> rfl

theorem tagEval_nilCallback (tag : List (BitVec 8)) :
    tagEval (some tag) none = .error () := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:51–53. Project the stored tag bytes. -/
def tagString (tag : Option (List (BitVec 8))) : Except Unit (List (BitVec 8)) :=
  match tag with
  | none => .error ()
  | some bytes => .ok bytes

theorem tagString_verbatim (bytes : List (BitVec 8)) :
    tagString (some bytes) = .ok bytes := rfl

theorem tagString_nil : tagString none = .error () := rfl

/-- Go 1.27.0 go/build/constraint/expr.go:64–66. Evaluate the child
with the same callback, then negate its normal result. -/
def notEval {Callback : Type} (child : Option (Callback → Except Unit Bool))
    (callback : Callback) : Except Unit Bool :=
  match child with
  | none => .error ()
  | some eval => (eval callback).map Bool.not

theorem notEval_result {Callback : Type} (eval : Callback → Except Unit Bool)
    (callback : Callback) (b : Bool) (h : eval callback = .ok b) :
    notEval (some eval) callback = .ok (!b) := by
  simp [notEval, h, Except.map]

theorem notEval_panic {Callback : Type} (eval : Callback → Except Unit Bool)
    (callback : Callback) (h : eval callback = .error ()) :
    notEval (some eval) callback = .error () := by
  simp [notEval, h, Except.map]

theorem notEval_missingChild {Callback : Type} (callback : Callback) :
    notEval none callback = .error () := rfl

end GoLean.Go.Build.Constraint
