import Init.Data.List.Sort.Lemmas

namespace GoLean.Go.Types.InterfaceMetadata

structure Method where
  identity : Nat
  name : String
  receiver : Nat

structure EmbeddedLink where
  identity : Nat
  named : Option Nat

structure InterfaceView where
  identity : Nat
  methods : List Method
  embeddeds : List EmbeddedLink
  implicit : Bool

def newInterfaceType (methods : List Method) (embeddeds : List EmbeddedLink) : InterfaceView :=
  let identity := if methods.isEmpty && embeddeds.isEmpty then 1 else 2
  let ordered := methods.mergeSort (fun a b => a.name ≤ b.name)
  ⟨identity, ordered.map (fun m => if m.receiver == 0 then {m with receiver := identity} else m),
    embeddeds, false⟩

def newInterface (methods : List Method) (embeddeds : List Nat) : InterfaceView :=
  newInterfaceType methods (embeddeds.map (fun id => ⟨id,some id⟩))

def interfaceNumExplicitMethods (t : InterfaceView) : Nat := t.methods.length
def interfaceExplicitMethod (t : InterfaceView) (index : Nat) : Option Method := t.methods[index]?
def interfaceExplicitMethods (t : InterfaceView) (limit : Nat) : List Method := t.methods.take limit
def interfaceNumEmbeddeds (t : InterfaceView) : Nat := t.embeddeds.length
def interfaceEmbeddedType (t : InterfaceView) (index : Nat) : Option EmbeddedLink := t.embeddeds[index]?
def interfaceEmbedded (t : InterfaceView) (index : Nat) : Option Nat :=
  (interfaceEmbeddedType t index).bind (·.named)
def interfaceEmbeddedTypes (t : InterfaceView) (limit : Nat) : List EmbeddedLink := t.embeddeds.take limit
def interfaceUnderlying (t : InterfaceView) : Nat := t.identity
def interfaceMarkImplicit (t : InterfaceView) : InterfaceView := {t with implicit := true}
def interfaceIsImplicit (t : InterfaceView) : Bool := t.implicit

theorem newInterface_empty : (newInterface [] []).identity = 1 := rfl
theorem newInterfaceType_empty : (newInterfaceType [] []).identity = 1 := rfl
theorem interfaceNumExplicitMethods_empty : interfaceNumExplicitMethods ⟨1,[],[],false⟩ = 0 := rfl
theorem interfaceExplicitMethod_first (t : InterfaceView) (m : Method) (rest : List Method) :
    interfaceExplicitMethod {t with methods := m :: rest} 0 = some m := rfl
theorem interfaceExplicitMethods_stop (t : InterfaceView) (a b : Method) (rest : List Method) :
    interfaceExplicitMethods {t with methods := a :: b :: rest} 1 = [a] := rfl
theorem interfaceNumEmbeddeds_empty : interfaceNumEmbeddeds ⟨1,[],[],false⟩ = 0 := rfl
theorem interfaceEmbedded_plain (t : InterfaceView) (i : Nat) (rest : List EmbeddedLink) :
    interfaceEmbedded {t with embeddeds := ⟨i,none⟩ :: rest} 0 = none := rfl
theorem interfaceEmbeddedType_first (t : InterfaceView) (e : EmbeddedLink) (rest : List EmbeddedLink) :
    interfaceEmbeddedType {t with embeddeds := e :: rest} 0 = some e := rfl
theorem interfaceEmbeddedTypes_stop (t : InterfaceView) (a b : EmbeddedLink) (rest : List EmbeddedLink) :
    interfaceEmbeddedTypes {t with embeddeds := a :: b :: rest} 1 = [a] := rfl
theorem interfaceUnderlying_identity (t : InterfaceView) : interfaceUnderlying t = t.identity := rfl
theorem interfaceMarkImplicit_set (t : InterfaceView) : (interfaceMarkImplicit t).implicit = true := rfl
theorem interfaceIsImplicit_stored (t : InterfaceView) : interfaceIsImplicit t = t.implicit := rfl

end GoLean.Go.Types.InterfaceMetadata
