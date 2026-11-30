import GoLean.Go.Types.VariableState

namespace GoLean.Go.Types

structure ObjectState where
  data : VarObject
  parent : Option Nat
  order : BitVec 32
  scopePosition : Int

inductive ObjectFault where
  | nilReceiver
  | zeroOrder
  | abstractMethod

private def readState (get : ObjectState → α) (receiver : Option ObjectState) :
    Except ObjectFault α :=
  match receiver with
  | none => .error .nilReceiver
  | some obj => .ok (get obj)

def objectParent := readState ObjectState.parent
def objectPos := readState (fun obj => obj.data.position)
def objectPkg := readState (fun obj => obj.data.pkg)
def objectName := readState (fun obj => obj.data.name)
def objectType := readState (fun obj => obj.data.typ)
def objectString (_ : Option ObjectState) : Except ObjectFault (List Nat) := .error .abstractMethod
def objectOrder := readState ObjectState.order
def objectScopePos := readState ObjectState.scopePosition

def objectSetParent (obj : Option ObjectState) (parent : Option Nat) :=
  readState (fun o => { o with parent }) obj

def objectSetType (obj : Option ObjectState) (typ : TypeRef) :=
  readState (fun o => { o with data := {o.data with typ} }) obj

def objectSetOrder (obj : Option ObjectState) (order : BitVec 32) : Except ObjectFault ObjectState :=
  if order == 0 then .error .zeroOrder
  else readState (fun o => { o with order }) obj

def objectSetScopePos (obj : Option ObjectState) (scopePosition : Int) :=
  readState (fun o => { o with scopePosition }) obj

theorem objectParent_reads (obj : ObjectState) : objectParent (some obj) = .ok obj.parent := rfl
theorem objectPos_reads (obj : ObjectState) : objectPos (some obj) = .ok obj.data.position := rfl
theorem objectPkg_reads (obj : ObjectState) : objectPkg (some obj) = .ok obj.data.pkg := rfl
theorem objectName_reads (obj : ObjectState) : objectName (some obj) = .ok obj.data.name := rfl
theorem objectType_reads (obj : ObjectState) : objectType (some obj) = .ok obj.data.typ := rfl
theorem objectString_abstract (obj : Option ObjectState) : objectString obj = .error .abstractMethod := rfl
theorem objectOrder_reads (obj : ObjectState) : objectOrder (some obj) = .ok obj.order := rfl
theorem objectScopePos_reads (obj : ObjectState) : objectScopePos (some obj) = .ok obj.scopePosition := rfl

theorem objectSetParent_only (obj : ObjectState) (parent : Option Nat) :
    objectSetParent (some obj) parent = .ok {obj with parent} := rfl
theorem objectSetType_only (obj : ObjectState) (typ : TypeRef) :
    objectSetType (some obj) typ = .ok {obj with data := {obj.data with typ}} := rfl
theorem objectSetOrder_rejectZero (obj : Option ObjectState) :
    objectSetOrder obj 0 = .error .zeroOrder := rfl
theorem objectSetOrder_only (obj : ObjectState) (order : BitVec 32) (h : order ≠ 0) :
    objectSetOrder (some obj) order = .ok {obj with order} := by simp only [objectSetOrder, beq_iff_eq, ite_eq_right h, readState]
theorem objectSetScopePos_only (obj : ObjectState) (s : Int) :
    objectSetScopePos (some obj) s = .ok {obj with scopePosition := s} := rfl

end GoLean.Go.Types
