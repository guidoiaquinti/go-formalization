import GoLean.Go.Types.ObjectID

namespace GoLean.Go.Types.TypeSetMethods

open GoLean.Go.Types.ObjectID

structure Method where
  identity : Nat
  obj : Object

def numMethods (methods : List Method) := methods.length

def method (methods : List Method) (i : Int) : Option Method :=
  if i < 0 then none else methods[i.toNat]?

private def scan (pkg : PackagePath) (name : Bytes) (fold : Bool) :
    List Method → Nat → Option (Nat × Method)
  | [], _ => none
  | head :: tail, i =>
    if sameId head.obj pkg name fold then some (i, head)
    else scan pkg name fold tail (i+1)

/-- go/types/lookup.go:664–674 returns the first matching function, except
    that the blank identifier never matches. None denotes (-1, nil). -/
def methodIndex (methods : List Method) (pkg : PackagePath) (name : Bytes) (fold : Bool) :
    Option (Nat × Method) :=
  if name == [95] then none else scan pkg name fold methods 0

def lookupMethod := methodIndex

theorem numMethods_cons (m : Method) (ms : List Method) :
    numMethods (m :: ms) = numMethods ms + 1 := rfl

theorem method_first (m : Method) (ms : List Method) :
    method (m :: ms) 0 = some m := rfl

theorem methodIndex_blank (ms : List Method) (pkg : PackagePath) (fold : Bool) :
    methodIndex ms pkg [95] fold = none := rfl

theorem methodIndex_first (m : Method) (ms : List Method) (pkg : PackagePath) (name : Bytes)
    (fold : Bool) (nonblank : name ≠ [95]) (matching : sameId m.obj pkg name fold = true) :
    methodIndex (m :: ms) pkg name fold = some (0, m) := by
  simp [methodIndex, scan, nonblank, matching]

theorem lookupMethod_delegates (ms : List Method) (pkg : PackagePath) (name : Bytes) (fold : Bool) :
    lookupMethod ms pkg name fold = methodIndex ms pkg name fold := rfl

end GoLean.Go.Types.TypeSetMethods
