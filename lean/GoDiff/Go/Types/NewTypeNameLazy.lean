import GoDiff.Math.Bits.Tuple
import GoLean.Go.Types.NewTypeNameLazy

open GoLean.Go.Types.NewTypeNameLazy

def main : IO Unit := runTuple fun row => do
  let pos :: pkg :: loader :: name := row | throw (IO.userError "incomplete lazy type request")
  let label := String.ofList (name.map fun point => Char.ofNat point.toNat)
  let result := newTypeNameLazy 0 pos.toNat (if pkg == 0 then none else some pkg.toNat)
    label (if loader == 0 then none else some loader.toNat)
  let another := newTypeNameLazy result.next pos.toNat result.object.packageIdentity label result.named.loader
  let links := result.object.typeIdentity == result.named.identity &&
    result.named.objectIdentity == result.object.identity
  let fresh := result.object.identity != another.object.identity && result.named.identity != another.named.identity
  let obj := result.object
  let named := result.named
  return s!"{obj.position}:{obj.packageIdentity.getD 0}:{obj.name}:{named.loader.isSome}:{named.state}:{named.rhs.isNone}:{named.methodCount}:{result.callbackCalls}:{links}:{fresh}"
