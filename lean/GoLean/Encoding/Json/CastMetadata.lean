namespace GoLean.Encoding.Json.CastMetadata

inductive Kind where
  | ordinary | pointer | interface
deriving DecidableEq, Inhabited

structure Shape where
  identity : Nat
  kind : Kind := .ordinary
  element : Option Nat := none
  named : Bool := false
  methods : Nat := 0
  addressMethods : Nat := 0
deriving Inhabited

private def covers (offered required : Nat) : Bool := offered &&& required == required

def castableTo (source target : Shape) : Bool :=
  match target.kind with
  | .interface => covers source.addressMethods target.methods
  | .pointer => !target.named && target.element == some source.identity
  | .ordinary => source.identity == target.identity

def assertCastableTo (target : Shape) (marshal : Bool) : Nat :=
  let accepted :=
    match target.kind with
    | .interface => true
    | .pointer => !target.named
    | .ordinary => marshal
  if accepted then 0 else if marshal then 1 else 2

def castTo (target : Shape) : Nat :=
  match target.kind with
  | .ordinary => 0
  | .pointer => 1
  | .interface => 2

def castableToFromAny (types : List Shape) (target : Shape) : Bool :=
  types.any (fun source => castableTo source target)

def implements (source target : Shape) : Bool × Bool :=
  if covers source.methods target.methods then (false,true)
  else if covers source.addressMethods target.methods then (true,true)
  else (false,false)

def implementsAny (source : Shape) (types : List Shape) : Bool :=
  types.any (fun target => (implements source target).2)

structure AddressableValue where
  typeIdentity : Nat
  forcedAddress : Bool
  canAddress : Bool
  zero : Bool

def newAddressableValue (typ : Shape) : AddressableValue :=
  ⟨typ.identity, true, true, true⟩

theorem castableTo_ordinary (a b : Shape) (h : b.kind = .ordinary) :
    castableTo a b = (a.identity == b.identity) := by simp [castableTo,h]
theorem assertCastableTo_namedPointer :
    assertCastableTo ⟨0,.pointer,some 1,true,0,0⟩ true = 1 := rfl
theorem castTo_interface : castTo ⟨0,.interface,none,false,1,0⟩ = 2 := rfl
theorem castableToFromAny_empty (s : Shape) : castableToFromAny [] s = false := rfl
theorem implements_preferValue :
    implements ⟨0,.ordinary,none,false,1,1⟩ ⟨1,.interface,none,false,1,0⟩ = (false,true) := rfl
theorem implementsAny_empty (s : Shape) : implementsAny s [] = false := rfl
theorem newAddressableValue_zero (typ : Shape) :
    (newAddressableValue typ).typeIdentity = typ.identity ∧
    (newAddressableValue typ).zero = true := ⟨rfl, rfl⟩

end GoLean.Encoding.Json.CastMetadata
