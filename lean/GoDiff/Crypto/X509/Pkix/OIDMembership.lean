import GoDiff.Math.Bits.Tuple
import GoLean.Crypto.X509.Pkix.OIDMembership

open GoLean.Crypto.X509.Pkix

private def readOID (fields : List Int) : IO (List Int × List Int) := do
  let size :: rest := fields | throw (IO.userError "missing OID length")
  if size < 0 || size.toNat > rest.length then
    throw (IO.userError s!"invalid OID length: {size}")
  return (rest.take size.toNat, rest.drop size.toNat)

def main : IO Unit := runTuple fun row => do
  let count :: fields := row | throw (IO.userError "missing attribute count")
  if count < 0 then
    throw (IO.userError "negative attribute count")
  let (oid, firstTail) ← readOID fields
  let mut remaining := firstTail
  let mut attributeTypes : Array (List Int) := #[]
  for _ in [:count.toNat] do
    let (attrType, tail) ← readOID remaining
    attributeTypes := attributeTypes.push attrType
    remaining := tail
  if !remaining.isEmpty then
    throw (IO.userError "extra OID fields")
  return toString (oidInAttributeTypeAndValue oid attributeTypes.toList)
