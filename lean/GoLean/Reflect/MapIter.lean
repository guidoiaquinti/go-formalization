namespace GoLean.Reflect.MapIter

abbrev Entry := Nat × Nat

inductive Position where
  | fresh
  | current (entry : Entry) (rest : List Entry)
  | exhausted

structure Iterator where
  attached : Option (List Entry)
  position : Position

inductive Input where
  | zero
  | map (entries : List Entry)
  | other

/-- Go 1.27.0 src/reflect/map.go:399–405. Replace the associated map
and clear the cursor, or reject a non-map value before modifying it. -/
def reset (iter : Iterator) (input : Input) : Nat × Iterator :=
  match input with
  | .zero => (0, ⟨none, .fresh⟩)
  | .map entries => (0, ⟨some entries, .fresh⟩)
  | .other => (7, iter)

private def access (position : Position) : Except Nat Entry :=
  match position with
  | .fresh => .error 1
  | .current entry _ => .ok entry
  | .exhausted => .error 2

/-- Go 1.27.0 src/reflect/map.go:288–300. Read the current copied key. -/
def key (iter : Iterator) : Except Nat Nat := (access iter.position).map Prod.fst

/-- Go 1.27.0 src/reflect/map.go:332–344. Read the current copied value. -/
def value (iter : Iterator) : Except Nat Nat := (access iter.position).map Prod.snd

private def advance (entries : List Entry) : Bool × Position :=
  match entries with
  | [] => (false, .exhausted)
  | e :: rest => (true, .current e rest)

/-- Go 1.27.0 src/reflect/map.go:378–393. Advance within an arbitrary
enumeration of a stable map. An absent map differs from an attached empty map. -/
def next (iter : Iterator) : Except Nat Bool × Iterator :=
  match iter.attached with
  | none => (.error 5, iter)
  | some all =>
    match iter.position with
    | .exhausted => (.error 6, iter)
    | .fresh =>
      let (more, state) := advance all
      (.ok more, {iter with position := state})
    | .current _ rest =>
      let (more, state) := advance rest
      (.ok more, {iter with position := state})

theorem key_fresh (map : Option (List Entry)) : key ⟨map, .fresh⟩ = .error 1 := rfl
theorem value_fresh (map : Option (List Entry)) : value ⟨map, .fresh⟩ = .error 1 := rfl
theorem next_detached (position : Position) : (next ⟨none, position⟩).1 = .error 5 := rfl
theorem reset_wrongKind (iter : Iterator) : reset iter .other = (7, iter) := rfl

end GoLean.Reflect.MapIter
