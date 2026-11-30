import GoLean.Go.Types.ObjectID
import GoDiff.Math.Bits.Tuple

open GoLean.Go.Types.ObjectID

private def packages : List PackagePath :=
  [none, some [], some ("alpha/a".toUTF8.data.toList.map UInt8.toNat),
    some ("alpha/a".toUTF8.data.toList.map UInt8.toNat), some ("beta/b".toUTF8.data.toList.map UInt8.toNat)]

private def code (bytes : Bytes) : String := String.intercalate "," (bytes.map toString)

def main : IO Unit := runTuple fun row => do
  let p :: q :: fold :: length :: bytes := row | throw (IO.userError "invalid object identifier fixture")
  let some a := packages[p.toNat]? | throw (IO.userError "invalid object package")
  let some b := packages[q.toNat]? | throw (IO.userError "invalid lookup package")
  let name := (bytes.take length.toNat).map Int.toNat
  let lookup := (bytes.drop length.toNat).map Int.toNat
  let obj : Object := ⟨a, name⟩
  return s!"{isExported name}|{code (id a name)}|{objectExported obj}|{code (objectId obj)}|{sameId obj b lookup (fold != 0)}|{samePkg a b}"
