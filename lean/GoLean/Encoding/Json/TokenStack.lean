import GoLean.Encoding.Json.StateEntryFlags

namespace GoLean.Encoding.Json.TokenStack

open StateEntryFlags

abbrev Entry := BitVec 64

structure Machine where
  stack : List Entry := []
  last : Entry := 0
  capacity : Option Nat := none
  deriving Inhabited

inductive Outcome where
  | ok | notString | invalidNamespace | depth | mismatch | missingValue | bounds
  deriving DecidableEq

private def object : Entry := 0x8000000000000000

/-- Go 1.27.0 encoding/json/jsontext/state.go:239. -/
def reset (m : Machine) : Machine :=
  ⟨[],0,m.capacity.filter (· ≤ 1024)⟩

/-- Go 1.27.0 encoding/json/jsontext/state.go:249. -/
def depth (m : Machine) : Nat := m.stack.length+1

/-- Go 1.27.0 encoding/json/jsontext/state.go:255. The boolean marks the
separate Last cell, rather than a cell in the backing stack. -/
def index (m : Machine) (i : Int) : Option (Bool × Entry) :=
  if i == Int.ofNat m.stack.length then some (true,m.last)
  else if i < 0 then none
  else (m.stack[i.toNat]?).map (false, ·)

/-- Go 1.27.0 encoding/json/jsontext/state.go:264. -/
def depthLength (m : Machine) : Nat × Nat := (depth m,entryLength m.last)

/-- Go 1.27.0 encoding/json/jsontext/state.go:270. -/
def appendLiteral (m : Machine) : Outcome × Machine :=
  if needObjectName m.last then (.notString,m)
  else if !isValidNamespace m.last then (.invalidNamespace,m)
  else (.ok,{ m with last := increment m.last })

/-- Go 1.27.0 encoding/json/jsontext/state.go:284. -/
def appendString (m : Machine) : Outcome × Machine :=
  if !isValidNamespace m.last then (.invalidNamespace,m)
  else (.ok,{ m with last := increment m.last })

/-- Go 1.27.0 encoding/json/jsontext/state.go:296. -/
def appendNumber := appendLiteral

private def descend (m : Machine) (entry : Entry) : Outcome × Machine :=
  if needObjectName m.last then (.notString,m)
  else if !isValidNamespace m.last then (.invalidNamespace,m)
  else if m.stack.length == 10000 then (.depth,m)
  else (.ok,{ m with stack := m.stack ++ [increment m.last], last := entry })

/-- Go 1.27.0 encoding/json/jsontext/state.go:302. -/
def pushObject (m : Machine) : Outcome × Machine := descend m object

private def ascend (m : Machine) : Outcome × Machine :=
  match m.stack.getLast? with
  | none => (.bounds,m)
  | some previous => (.ok,{ m with stack := m.stack.dropLast,last := previous })

/-- Go 1.27.0 encoding/json/jsontext/state.go:320. -/
def popObject (m : Machine) : Outcome × Machine :=
  if !isObject m.last then (.mismatch,m)
  else if needObjectValue m.last then (.missingValue,m)
  else if !isValidNamespace m.last then (.invalidNamespace,m)
  else ascend m

/-- Go 1.27.0 encoding/json/jsontext/state.go:337. -/
def pushArray (m : Machine) : Outcome × Machine := descend m 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:355. -/
def popArray (m : Machine) : Outcome × Machine :=
  if !isArray m.last || m.stack.isEmpty then (.mismatch,m)
  else if !isValidNamespace m.last then (.invalidNamespace,m)
  else ascend m

/-- Go 1.27.0 encoding/json/jsontext/state.go:372. -/
def needIndent (m : Machine) (next : BitVec 8) : Nat :=
  let willEnd := next == 125 || next == 93
  if depth m == 1 || entryLength m.last == 0 && willEnd then 0
  else if entryLength m.last == 0 || needImplicitComma m.last next then depth m
  else if willEnd then depth m-1
  else 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:403. -/
def needDelim (m : Machine) (next : BitVec 8) : Nat :=
  if needImplicitColon m.last then 58
  else if needImplicitComma m.last next && !m.stack.isEmpty then 44
  else 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:389. -/
def mayAppendDelim (m : Machine) (out : List Nat) (next : BitVec 8) : List Nat :=
  let delim := needDelim m next
  if delim == 0 then out else out ++ [delim]

/-- Go 1.27.0 encoding/json/jsontext/state.go:421. -/
def invalidateDisabledNamespaces (m : Machine) : Machine :=
  let change e := if isActiveNamespace e then e else invalidateNamespace e
  { m with stack := m.stack.map change,last := change m.last }

/-- Go 1.27.0 encoding/json/jsontext/state.go:72. -/
def stateNeedObjectValue (m : Machine) : Bool := needObjectValue m.last

theorem reset_largeCapacity (m : Machine) (n : Nat) (cap : m.capacity = some n)
    (large : 1024 < n) : (reset m).capacity = none := by
  simpa [reset,cap] using large

theorem depth_empty (entry : Entry) : depth { last := entry } = 1 := rfl

theorem index_last (m : Machine) : index m (Int.ofNat m.stack.length) = some (true,m.last) := by
  simp [index]

theorem depthLength_root (entry : Entry) :
    depthLength { last := entry } = (1,entryLength entry) := rfl

theorem appendLiteral_requiresName (m : Machine) (h : needObjectName m.last = true) :
    appendLiteral m = (.notString,m) := by simp [appendLiteral,h]

theorem appendString_valid (m : Machine) (h : isValidNamespace m.last = true) :
    (appendString m).2.last = increment m.last := by simp [appendString,h]

theorem appendNumber_requiresName (m : Machine) (h : needObjectName m.last = true) :
    appendNumber m = (.notString,m) := appendLiteral_requiresName m h

theorem pushObject_root :
    (pushObject {}).1 = .ok ∧ (pushObject {}).2.last = 0x8000000000000000 := ⟨rfl,rfl⟩

theorem popObject_valueRequired :
    (popObject { stack := [1], last := 0x8000000000000001 }).1 = .missingValue := rfl

theorem pushArray_root :
    (pushArray {}).1 = .ok ∧ (pushArray {}).2.stack = [1] := ⟨rfl,rfl⟩

theorem popArray_virtualRoot (word : Entry) :
    (popArray { last := word }).1 = .mismatch := by simp [popArray]

theorem needIndent_root (word : Entry) (kind : BitVec 8) :
    needIndent { last := word } kind = 0 := rfl

theorem needDelim_firstObjectValue (kind : BitVec 8) :
    needDelim { stack := [1], last := 0x8000000000000001 } kind = 58 := rfl

theorem mayAppendDelim_firstObjectValue (out : List Nat) (kind : BitVec 8) :
    mayAppendDelim { stack := [1], last := 0x8000000000000001 } out kind = out ++ [58] := rfl

theorem invalidateDisabledNamespaces_active (m : Machine) (active : isActiveNamespace m.last = true) :
    (invalidateDisabledNamespaces m).last = m.last := by simp [invalidateDisabledNamespaces,active]

theorem stateNeedObjectValue_oddObject :
    stateNeedObjectValue { last := 0x8000000000000001 } = true := rfl

end GoLean.Encoding.Json.TokenStack
