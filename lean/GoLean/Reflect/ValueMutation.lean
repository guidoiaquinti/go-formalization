namespace GoLean.Reflect

structure MutationState where
  kind : Nat
  length : Nat := 0
  capacity : Nat := 0
  nil : Bool := false
  backing : List Nat := []
  zero : Bool := false
  detached : Bool := false
  grown : Bool := false
  deriving DecidableEq

private def assign (s : MutationState) (route : Nat) (sliceOnly : Bool) : Except String Unit :=
  if s.kind == 0 then .error "kind0"
  else if route == 2 then .error "readonly"
  else if route == 0 then .error "unaddressable"
  else if sliceOnly && s.kind != 23 then .error s!"kind{s.kind}" else .ok ()

/-- Go 1.27.0, reflect/value.go:2270–2292. -/
def valueSetLen (s : MutationState) (route : Nat) (n : Int) : Except String MutationState := do
  assign s route true
  if n < 0 || n > s.capacity then throw "bounds"
  return {s with length := n.toNat}

def valueSetCap (s : MutationState) (route : Nat) (n : Int) : Except String MutationState := do
  assign s route true
  if n < s.length || n > s.capacity then throw "bounds"
  return {s with capacity := n.toNat}

/-- Go 1.27.0, reflect/value.go:2744–2761 and runtime/slice.go reflect_growslice.
In the allocating branch the result records the minimum capacity, not
a size-class-dependent exact capacity. Old backing bytes are preserved. -/
def valueGrow (s : MutationState) (route width : Nat) (n : Int) : Except String MutationState := do
  assign s route true
  if n < 0 then throw "negative"
  let required := n.toNat + s.length
  if required ≥ 2^(width-1) then throw "overflow"
  if required > s.capacity then
    return {s with capacity := required, nil := false, detached := true, grown := true}
  return s

/-- Go 1.27.0, reflect/value.go:2788–2800. No assignability gate:
Clear acts on the elements or map, rather than replacing its header. -/
def valueClear (s : MutationState) : Except String MutationState :=
  if s.kind == 23 then
    .ok {s with backing := List.replicate s.length 0 ++ s.backing.drop s.length}
  else if s.kind == 21 then .ok {s with length := 0}
  else .error s!"kind{s.kind}"

/-- Go 1.27.0, reflect/value.go:1801–1851. -/
def valueSetZero (s : MutationState) (route : Nat) : Except String MutationState := do
  assign s route false
  if s.kind == 23 || s.kind == 21 then
    return {s with length := 0, capacity := 0, nil := true, detached := !s.nil}
  else return {s with zero := true}

theorem valueSetLen_invalid (n : Int) : valueSetLen ⟨0,0,0,false,[],false,false,false⟩ 1 n =
    .error "kind0" := rfl
theorem valueSetCap_invalid (n : Int) : valueSetCap ⟨0,0,0,false,[],false,false,false⟩ 1 n =
    .error "kind0" := rfl
theorem valueGrow_invalid (n : Int) : valueGrow ⟨0,0,0,false,[],false,false,false⟩ 1 64 n =
    .error "kind0" := rfl
theorem valueClear_invalid : valueClear ⟨0,0,0,false,[],false,false,false⟩ = .error "kind0" := rfl
theorem valueSetZero_invalid : valueSetZero ⟨0,0,0,false,[],false,false,false⟩ 1 = .error "kind0" := rfl

end GoLean.Reflect
