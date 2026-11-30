import GoLean.Go.Types.ObjectFields
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types

private def typ (tag : Int) : TypeRef :=
  if tag == 0 then .nilInterface else if tag == 1 then .typedNil 1 else .value tag.toNat

private def identity (tag : Int) : Option Nat := if tag == 0 then none else some tag.toNat
private def refWire (tag : Option Nat) := (tag.map toString).getD "nil"
private def typeWire : TypeRef → String
  | .nilInterface => "nil"
  | .typedNil _ => "typedNil"
  | .value tag => toString tag

private def bytes (raw : List Nat) := String.intercalate "," (raw.map toString)
private def orderWire (word : BitVec 32) := toString word.toNat

private def result (wire : α → String) : Except ObjectFault α → String
  | .ok value => wire value
  | .error .nilReceiver => "nilpanic"
  | .error .zeroOrder => "assertion"
  | .error .abstractMethod => "abstract"

private def state (obj : ObjectState) := String.intercalate "/" [
  refWire obj.parent, toString obj.data.position, refWire obj.data.pkg, bytes obj.data.name,
  typeWire obj.data.typ, orderWire obj.order, toString obj.scopePosition]

def main : IO Unit := runTuple fun fields => do
  let live :: parent :: pos :: pkg :: kind :: order :: scopePos ::
    nextParent :: nextKind :: nextOrder :: nextPos :: name := fields |
    throw (IO.userError "expected object metadata and replacements")
  let obj : Option ObjectState := if live == 0 then none else some
    ⟨⟨pos, identity pkg, name.map Int.toNat, typ kind⟩, identity parent, BitVec.ofInt 32 order, scopePos⟩
  return String.intercalate "|" [
    result refWire (objectParent obj), result toString (objectPos obj), result refWire (objectPkg obj),
    result bytes (objectName obj), result typeWire (objectType obj), result bytes (objectString obj),
    result orderWire (objectOrder obj), result toString (objectScopePos obj),
    result state (objectSetParent obj (identity nextParent)), result state (objectSetType obj (typ nextKind)),
    result state (objectSetOrder obj (BitVec.ofInt 32 nextOrder)), result state (objectSetScopePos obj nextPos)]
