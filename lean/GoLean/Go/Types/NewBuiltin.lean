namespace GoLean.Go.Types.NewBuiltin

def builtinNames : Array String :=
  #["append", "cap", "clear", "close", "complex", "copy", "delete", "imag", "len", "make",
    "max", "min", "new", "panic", "print", "println", "real", "recover", "Add", "Alignof",
    "Offsetof", "Sizeof", "Slice", "SliceData", "String", "StringData", "assert", "trace"]

structure Builtin where
  identity : Nat
  builtinId : Int
  name : String
  typeIsInvalid : Bool
  parent : Option Nat
  pos : Nat
  packageIdentity : Option Nat
  order : Nat
  scopePos : Nat

/-- Go 1.27.0, go/types/object.go:505–513 and universe.go:142–217.
Read the indexed builtin name and construct a fresh descriptor with
the invalid type and zero values in the remaining embedded fields. -/
def newBuiltin (next : Nat) (id : Int) : Except Unit (Builtin × Nat) :=
  if id < 0 then .error ()
  else
    match builtinNames[id.toNat]? with
    | none => .error ()
    | some name => .ok (⟨next, id, name, true, none, 0, none, 0, 0⟩, next + 1)

theorem negative_id (next : Nat) (id : Int) (negative : id < 0) :
    newBuiltin next id = .error () := by
  simp [newBuiltin, negative]

private theorem builtin_table_size : builtinNames.size = 28 := rfl

theorem past_end (next id : Nat) (outside : 28 ≤ id) :
    newBuiltin next (Int.ofNat id) = .error () := by
  have outsideTable : builtinNames.size ≤ id := builtin_table_size ▸ outside
  simp [newBuiltin, Array.getElem?_eq_none outsideTable]

theorem default_object (next id : Nat) (name : String) (found : builtinNames[id]? = some name) :
    newBuiltin next (Int.ofNat id) =
      .ok (⟨next, Int.ofNat id, name, true, none, 0, none, 0, 0⟩, next + 1) := by
  simp [newBuiltin, found]

theorem consecutive_allocations (next id : Nat) (first second : Builtin) (middle final : Nat)
    (a : newBuiltin next (Int.ofNat id) = .ok (first, middle))
    (b : newBuiltin middle (Int.ofNat id) = .ok (second, final)) :
    second.identity = first.identity + 1 := by
  cases h : builtinNames[id]? with
  | none => simp [newBuiltin, h] at a
  | some name =>
    rw [default_object next id name h] at a
    rw [default_object middle id name h] at b
    simp at a b
    rcases a with ⟨rfl, rfl⟩
    rcases b with ⟨rfl, rfl⟩
    rfl

theorem exact_pinned_names :
    (List.range 28).map (fun id => (newBuiltin 0 (Int.ofNat id)).toOption.map
      (fun result => result.1.name)) =
      (["append", "cap", "clear", "close", "complex", "copy", "delete", "imag", "len", "make",
        "max", "min", "new", "panic", "print", "println", "real", "recover", "Add", "Alignof",
        "Offsetof", "Sizeof", "Slice", "SliceData", "String", "StringData", "assert", "trace"].map some) := rfl

end GoLean.Go.Types.NewBuiltin
