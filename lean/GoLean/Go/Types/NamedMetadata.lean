namespace GoLean.Go.Types.NamedMetadata

structure InstanceView where
  origin : Nat
  originObject : Nat
  arguments : List Nat
  originMethods : Nat

structure NamedView where
  identity : Nat
  object : Nat
  instanceInfo : Option InstanceView
  params : Option (List Nat)
  rhs : Option Nat
  underlying : Option Nat
  methods : Nat

def namedObj (t : NamedView) : Nat :=
  (t.instanceInfo.map (·.originObject)).getD t.object

def namedOrigin (t : NamedView) : Nat :=
  (t.instanceInfo.map (·.origin)).getD t.identity

def namedTypeArgs (t : NamedView) : Option (List Nat) := t.instanceInfo.map (·.arguments)
def namedTypeParams (t : NamedView) : Option (List Nat) := t.params

def namedSetTypeParams (t : NamedView) (params : List Nat) : NamedView × List (Nat × Nat) :=
  ({t with params := if params.isEmpty then none else some params}, params.zipIdx)

def namedUnderlying (t : NamedView) : Option Nat := if t.rhs.isNone then none else t.underlying
def namedRhs (t : NamedView) : Option Nat := t.rhs

def namedSetUnderlying (t : NamedView) (typeId : Nat) : NamedView :=
  { t with rhs := some typeId, underlying := some typeId }

def namedNumMethods (t : NamedView) : Nat :=
  (t.instanceInfo.map (·.originMethods)).getD t.methods

theorem namedObj_origin (t : NamedView) (i : InstanceView) :
    namedObj {t with instanceInfo := some i} = i.originObject := rfl
theorem namedOrigin_self (t : NamedView) :
    namedOrigin {t with instanceInfo := none} = t.identity := rfl
theorem namedTypeArgs_origin (t : NamedView) :
    namedTypeArgs {t with instanceInfo := none} = none := rfl
theorem namedTypeParams_stored (t : NamedView) : namedTypeParams t = t.params := rfl
theorem namedSetTypeParams_empty (t : NamedView) :
    namedSetTypeParams t [] = ({t with params := none},[]) := rfl
theorem namedUnderlying_nil (t : NamedView) :
    namedUnderlying {t with rhs := none} = none := rfl
theorem namedRhs_stored (t : NamedView) : namedRhs t = t.rhs := rfl
theorem namedSetUnderlying_links (t : NamedView) (id : Nat) :
    (namedSetUnderlying t id).rhs = some id ∧ (namedSetUnderlying t id).underlying = some id :=
  ⟨rfl,rfl⟩
theorem namedNumMethods_origin (t : NamedView) (i : InstanceView) :
    namedNumMethods {t with instanceInfo := some i} = i.originMethods := rfl

end GoLean.Go.Types.NamedMetadata
