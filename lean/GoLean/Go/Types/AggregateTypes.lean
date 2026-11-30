namespace GoLean.Go.Types

inductive AggregateFault where
  | nilAccess
  | bounds
  | duplicate
  | excessTags

structure StructField where
  identity : Nat
  key : List Nat
  blank : Bool

structure StructState where
  identity : Nat
  fields : Option (List (Option StructField))
  tags : Option (List (List Nat))

structure TupleState where
  identity : Nat
  variables : List (Option Nat)

private def validate : List (Option StructField) → List (List Nat) → Except AggregateFault Unit
  | [], _ => .ok ()
  | none :: _, _ => .error .nilAccess
  | some f :: rest, keys =>
    if f.blank then validate rest keys
    else if keys.contains f.key then .error .duplicate
    else validate rest (f.key :: keys)

def structMarkComplete (s : Option StructState) : Except AggregateFault StructState :=
  match s with
  | none => .error .nilAccess
  | some s => .ok {s with fields := some (s.fields.getD [])}

def newStruct (id : Nat) (fields : Option (List (Option StructField))) (tags : Option (List (List Nat))) :
    Except AggregateFault StructState := do
  let fs := fields.getD []
  validate fs []
  if (tags.getD []).length > fs.length then throw .excessTags
  structMarkComplete (some ⟨id, fields, tags⟩)

def structNumFields (s : Option StructState) : Except AggregateFault Nat :=
  match s with
  | none => .error .nilAccess
  | some s => .ok (s.fields.getD []).length

private def readIndex (xs : List α) (i : Int) : Except AggregateFault α :=
  if i < 0 then .error .bounds else match xs[i.toNat]? with | some x => .ok x | none => .error .bounds

def structField (s : Option StructState) (i : Int) : Except AggregateFault (Option Nat) :=
  match s with
  | none => .error .nilAccess
  | some s => (readIndex (s.fields.getD []) i).map (Option.map StructField.identity)

def structTag (s : Option StructState) (i : Int) : Except AggregateFault (List Nat) :=
  match s with
  | none => .error .nilAccess
  | some s =>
    if i < 0 then .error .bounds else .ok ((s.tags.getD [])[i.toNat]?.getD [])

def structUnderlying (s : Option StructState) : Option Nat := s.map StructState.identity

def structFields (s : Option StructState) (yields : Nat) : Except AggregateFault (List (Option Nat)) :=
  match s with
  | none => .error .nilAccess
  | some s =>
    .ok (((s.fields.getD []).map (Option.map StructField.identity)).take (yields + 1))

def newTuple (id : Nat) (vars : List (Option Nat)) : Option TupleState :=
  if vars.isEmpty then none else some ⟨id, vars⟩

def tupleLen (t : Option TupleState) : Nat := (t.map (·.variables.length)).getD 0

def tupleAt (t : Option TupleState) (i : Int) : Except AggregateFault (Option Nat) :=
  match t with
  | none => .error .nilAccess
  | some t => readIndex t.variables i

def tupleUnderlying (t : Option TupleState) : Option Nat := t.map TupleState.identity

def tupleVariables (t : Option TupleState) (yields : Nat) : List (Option Nat) :=
  (t.map (·.variables.take (yields + 1))).getD []

theorem newStruct_empty (id : Nat) : newStruct id none none = .ok ⟨id, some [], none⟩ := rfl
theorem structMarkComplete_nil (id : Nat) (tags : Option (List (List Nat))) :
    structMarkComplete (some ⟨id, none, tags⟩) = .ok ⟨id, some [], tags⟩ := rfl
theorem structNumFields_live (s : StructState) :
    structNumFields (some s) = .ok (s.fields.getD []).length := rfl
theorem structField_nil (i : Int) : structField none i = .error .nilAccess := rfl
theorem structTag_negative (s : StructState) : structTag (some s) (-1) = .error .bounds := rfl
theorem structUnderlying_live (s : StructState) : structUnderlying (some s) = some s.identity := rfl
theorem structFields_live (s : StructState) (n : Nat) :
    structFields (some s) n = .ok (((s.fields.getD []).map (Option.map StructField.identity)).take (n+1)) := rfl

theorem newTuple_empty (id : Nat) : newTuple id [] = none := rfl
theorem tupleLen_nil : tupleLen none = 0 := rfl
theorem tupleAt_nil (i : Int) : tupleAt none i = .error .nilAccess := rfl
theorem tupleUnderlying_live (t : TupleState) : tupleUnderlying (some t) = some t.identity := rfl
theorem tupleVariables_nil (n : Nat) : tupleVariables none n = [] := rfl

end GoLean.Go.Types
