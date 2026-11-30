namespace GoLean.Encoding.Json.Indirect

inductive Kind where
  | invalid | root | leaf | rootPointer | leafPointer | number | boolean
deriving DecidableEq, Inhabited

structure View where
  kind : Kind
  forced : Bool
  addressable : Bool
  settable : Bool
  value : Nat := 0
deriving Inhabited

structure State where
  rootPresent : Bool
  leafPresent : Bool
  rootSeeded : Bool
  leafSeeded : Bool
deriving Inhabited

def indirect (s : State) (v : View) (mayAlloc : Bool) : State × View :=
  let root := v.kind == .rootPointer
  if !root && v.kind != .leafPointer then (s,v)
  else
    let present := if root then s.rootPresent else s.leafPresent
    if !present && (!mayAlloc || !v.settable) then (s,default)
    else
      let next := if root then { s with rootPresent := true } else { s with leafPresent := true }
      (next,⟨if root then .root else .leaf,false,true,true,0⟩)

private def field (s : State) (v : View) (i : Nat) : View :=
  let mk := fun kind value => View.mk kind v.forced v.addressable v.settable value
  match v.kind, i with
  | .root, 0 => mk .leafPointer 0
  | .root, 1 => mk .number (if s.rootSeeded then 41 else 0)
  | .leaf, 0 => mk .number (if s.leafSeeded then 73 else 0)
  | .leaf, 1 => mk .boolean (if s.leafSeeded then 1 else 0)
  | _, _ => default

def fieldByIndex (s : State) (v : View) (mayAlloc : Bool) : List Nat → State × View
  | [] => (s,v)
  | i :: rest =>
    let (s, v) := indirect s v mayAlloc
    if v.kind == .invalid then (s,v)
    else fieldByIndex s (field s v i) mayAlloc rest

theorem indirect_nilCannotSet (s : State) (h : s.rootPresent = false) :
    indirect s ⟨.rootPointer,true,false,false,0⟩ true = (s,default) := by
  simp [indirect,h]

theorem fieldByIndex_empty (s : State) (v : View) (allow : Bool) :
    fieldByIndex s v allow [] = (s,v) := rfl

end GoLean.Encoding.Json.Indirect
