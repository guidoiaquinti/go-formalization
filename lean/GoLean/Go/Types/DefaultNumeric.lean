namespace GoLean.Go.Types.DefaultNumeric

structure BasicView where
  kind : Int
  untypedNumeric : Bool

structure TypeView where
  identity : Nat
  basic : Option BasicView := none

structure Defaults where
  boolType : Nat
  intType : Nat
  runeType : Nat
  float64Type : Nat
  complex128Type : Nat
  stringType : Nat

def defaultType (d : Defaults) (t : TypeView) : Nat :=
  match t.basic with
  | none => t.identity
  | some b =>
    match b.kind with
    | 19 => d.boolType
    | 20 => d.intType
    | 21 => d.runeType
    | 22 => d.float64Type
    | 23 => d.complex128Type
    | 24 => d.stringType
    | _ => t.identity

def maxType (x y : TypeView) : Option Nat :=
  if x.identity == y.identity then some x.identity
  else
    match x.basic, y.basic with
    | some a, some b =>
      if a.untypedNumeric && b.untypedNumeric then
        some (if a.kind > b.kind then x.identity else y.identity)
      else none
    | _, _ => none

theorem defaultType_rune (d : Defaults) (id : Nat) (untyped : Bool) :
    defaultType d ⟨id,some ⟨21,untyped⟩⟩ = d.runeType := rfl

theorem maxType_same (t : TypeView) : maxType t t = some t.identity := by simp [maxType]

end GoLean.Go.Types.DefaultNumeric
