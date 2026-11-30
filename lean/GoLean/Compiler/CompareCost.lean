namespace GoLean.Compiler.CompareCost

inductive Atom
  | small | wide | text | iface | complex | float
  deriving DecidableEq

inductive ValueType
  | atom (a : Atom)
  | array (n : Nat) (elem : ValueType)

def valueSize : ValueType → Nat
  | .atom .small => 1
  | .atom .wide | .atom .complex | .atom .float => 8
  | .atom .text | .atom .iface => 16
  | .array n elem => n * valueSize elem

def valueAlignment : ValueType → Nat
  | .atom .small => 1
  | .atom .complex => 4
  | .atom _ => 8
  | .array _ elem => valueAlignment elem

def isRegularMemory : ValueType → Bool
  | .atom .small | .atom .wide => true
  | .atom _ => false
  | .array n elem => n == 0 || isRegularMemory elem

private def valueCanPanic : ValueType → Bool
  | .atom .iface => true
  | .atom _ => false
  | .array _ elem => valueCanPanic elem

def eqCanPanic : Sum ValueType (List (ValueType × Bool)) → Bool
  | .inl typ => valueCanPanic typ
  | .inr spec => spec.any (fun (typ, blank) => !blank && valueCanPanic typ)

def calculateCostForType (regSize : Nat) : ValueType → Nat
  | .atom .text | .atom .iface | .atom .complex => 2
  | .atom .wide => 8 / regSize
  | .atom _ => 1
  | .array n elem => n * calculateCostForType regSize elem

structure Field where
  typ : ValueType
  offset : Nat
  blank : Bool

def fieldEnd (f : Field) : Nat := f.offset + valueSize f.typ

def roundUp (x align : Nat) : Nat := (x + align - 1) / align * align

def fieldLayout (spec : List (ValueType × Bool)) (cursor : Nat) : List Field :=
  match spec with
  | [] => []
  | (typ, blank) :: rest =>
    let start := roundUp cursor (valueAlignment typ)
    ⟨typ, start, blank⟩ :: fieldLayout rest (start + valueSize typ)

def structAlignment (fields : List Field) : Nat :=
  fields.foldl (fun align f => max align (valueAlignment f.typ)) 1

private def loadAlignment (whole offset : Nat) : Nat :=
  ([8, 4, 2, 1].find? (fun align => align ≤ whole && offset % align == 0)).getD 1

private def stopRun (offset limit : Nat) (strict : Bool) (prev field : Field) : Bool :=
  fieldEnd prev != field.offset || field.blank || !isRegularMemory field.typ ||
    (strict && fieldEnd field - offset > limit)

private def runTail (offset limit : Nat) (strict : Bool) (prev : Field) (next : Nat) :
    List Field → Nat × Nat
  | [] => (fieldEnd prev - offset, next)
  | f :: rest =>
    if stopRun offset limit strict prev f then (fieldEnd prev - offset, next)
    else runTail offset limit strict f (next + 1) rest

def memrun (fields : List Field) (strict : Bool) (index : Nat) : Nat × Nat :=
  match fields.drop index with
  | [] => (0, index)
  | f :: rest =>
    runTail f.offset (loadAlignment (structAlignment fields) f.offset) strict f (index + 1) rest

def eqStructFieldCost (fields : List Field) (merge strict : Bool) (regSize index : Nat) :
    Nat × Nat × Nat :=
  if merge then
    let (size, next) := memrun fields strict index
    ((size + regSize - 1) / regSize, size, next)
  else
    match fields[index]? with
    | none => (0, 0, index)
    | some f => (calculateCostForType regSize f.typ, valueSize f.typ, index + 1)

def eqStructCost (fields : List Field) (merge strict : Bool) (regSize : Nat) : Nat :=
  let rec walk (index : Nat) : Nat → Nat
    | 0 => 0
    | fuel + 1 =>
      match fields[index]? with
      | none => 0
      | some f =>
        if f.blank then walk (index + 1) fuel else
        let (cost, _, next) := eqStructFieldCost fields merge strict regSize index
        cost + walk next fuel
  walk 0 fields.length

theorem isRegularMemory_small : isRegularMemory (.atom .small) = true := rfl
theorem eqCanPanic_interface : eqCanPanic (.inl (.array 2 (.atom .iface))) = true ∧
    eqCanPanic (.inr [(.atom .iface, true)]) = false := ⟨rfl, rfl⟩
theorem calculateCostForType_string : calculateCostForType 8 (.atom .text) = 2 := rfl
theorem memrun_single : memrun [⟨.atom .small, 0, false⟩] false 0 = (1, 1) := rfl
theorem eqStructFieldCost_single :
    eqStructFieldCost [⟨.atom .small, 0, false⟩] true false 8 0 = (1, 1, 1) := rfl
theorem eqStructCost_blank :
    eqStructCost [⟨.atom .iface, 0, true⟩] false false 8 = 0 := rfl

end GoLean.Compiler.CompareCost
