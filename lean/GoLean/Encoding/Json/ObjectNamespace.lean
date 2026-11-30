import GoLean.Encoding.Json.Wire.StringRead

namespace GoLean.Encoding.Json.ObjectNamespace

abbrev Bytes := List Nat

structure Names where
  entries : List Bytes := []
  lookup : Option (List Bytes) := none
  offsetCapacity : Option Nat := none
  byteCapacity : Option Nat := none
  deriving Inhabited

/-- Go 1.27.0 encoding/json/jsontext/state.go:724. Clears both slices and
the lookup map, releasing large backing arrays. -/
def reset (s : Names) : Names :=
  ⟨[],none,s.offsetCapacity.filter (· ≤ 64),s.byteCapacity.filter (· ≤ 1024)⟩

/-- Go 1.27.0 encoding/json/jsontext/state.go:737. -/
def length (s : Names) : Nat := s.entries.length

/-- Go 1.27.0 encoding/json/jsontext/state.go:742. -/
def getUnquoted (s : Names) (i : Int) : Option Bytes :=
  if i < 0 then none else s.entries[i.toNat]?

/-- Go 1.27.0 encoding/json/jsontext/state.go:751. -/
def lastUnquoted (s : Names) : Option Bytes := s.entries.getLast?

private def byteLength (s : Names) : Nat := s.entries.foldl (fun n b => n+b.length) 0

/-- Go 1.27.0 encoding/json/jsontext/state.go:766. The ordered entries
represent the byte buffer and end offsets, and lookup represents the set of map keys.
The lookup map can be created even if this insertion is a duplicate. -/
def insert (s : Names) (name : Bytes) (quoted : Bool) : Bool × Names :=
  let name := if quoted then (Wire.StringRead.appendUnquote [] name).1 else name
  let lookup :=
    if s.lookup.isNone && (length s > 64 || byteLength s > 1024) then some s.entries
    else s.lookup
  if (lookup.getD s.entries).contains name then (false,{ s with lookup })
  else (true,{ s with entries := s.entries ++ [name],lookup := lookup.map (name :: ·) })

/-- Go 1.27.0 encoding/json/jsontext/state.go:757. Short verbatim input
represents a slice bounds panic. -/
def insertQuoted (s : Names) (name : Bytes) (verbatim : Bool) : Option (Bool × Names) :=
  if verbatim then
    if name.length < 2 then none
    else some (insert s ((name.drop 1).take (name.length-2)) false)
  else some (insert s name true)

/-- Go 1.27.0 encoding/json/jsontext/state.go:763. -/
def insertUnquoted (s : Names) (name : Bytes) : Bool × Names := insert s name false

/-- Go 1.27.0 encoding/json/jsontext/state.go:810. -/
def removeLast (s : Names) : Option Names := do
  let last ← lastUnquoted s
  return { s with entries := s.entries.dropLast,
                  lookup := s.lookup.map (·.filter (· != last)) }

structure Stack where
  active : List Names := []
  inactive : List Names := []
  capacity : Option Nat := none

/-- Go 1.27.0 encoding/json/jsontext/state.go:681. -/
def stackReset (s : Stack) : Stack :=
  match s.capacity with
  | some n =>
    if n ≤ 1024 then ⟨[],s.active ++ s.inactive,s.capacity⟩ else {}
  | none => {}

/-- Go 1.27.0 encoding/json/jsontext/state.go:689. -/
def push (s : Stack) : Stack :=
  if s.active.length < s.capacity.getD 0 then
    let cell := reset (s.inactive.headD {})
    { s with active := s.active ++ [cell], inactive := s.inactive.drop 1 }
  else { s with active := s.active ++ [{}],capacity := some (s.active.length+1) }

/-- Go 1.27.0 encoding/json/jsontext/state.go:699. -/
def last (s : Stack) : Option Names := s.active.getLast?

/-- Go 1.27.0 encoding/json/jsontext/state.go:704. -/
def pop (s : Stack) : Option Stack := do
  let cell ← last s
  return { s with active := s.active.dropLast, inactive := cell :: s.inactive }

theorem reset_clears (s : Names) :
    (reset s).entries = [] ∧ (reset s).lookup = none := ⟨rfl,rfl⟩

theorem length_empty (lookup : Option (List Bytes)) : length { lookup } = 0 := rfl

theorem getUnquoted_negative (s : Names) : getUnquoted s (-1) = none := rfl

theorem lastUnquoted_single (name : Bytes) :
    lastUnquoted { entries := [name] } = some name := rfl

theorem insert_duplicate :
    (insert { entries := [[97]] } [97] false).1 = false := rfl

theorem insertQuoted_short : insertQuoted {} [34] true = none := rfl

theorem insertUnquoted_emptyName :
    (insertUnquoted {} []).2.entries = [[]] := rfl

theorem removeLast_single (name : Bytes) :
    (removeLast { entries := [name] }).map Names.entries = some [] := rfl

theorem stackReset_large :
    (stackReset { capacity := some 1025, active := [{}] }).capacity = none := rfl

theorem push_clearsReusedCell (n : Names) :
    ((push { capacity := some 1, inactive := [n] }).active.map Names.entries) = [[]] := rfl

theorem last_empty : last {} = none := rfl

theorem pop_empty : pop {} = none := rfl

end GoLean.Encoding.Json.ObjectNamespace
