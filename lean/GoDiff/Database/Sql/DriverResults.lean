import GoDiff.Math.Bits.Tuple
import GoLean.Database.Sql.DriverResults

open GoLean.Database.Sql.Driver

private def render (result : BitVec 64 × Option String) : String :=
  s!"{result.1.toInt}:{result.2.getD ""}"

def main : IO Unit := runTuple fun row => do
  let [n] := row | throw (IO.userError "expected signed row count")
  let count := BitVec.ofInt 64 n
  return String.intercalate "|" ([rowsAffected count, rowsLastInsertId count,
    noRowsLastInsertId, noRowsAffected].map render)
