import GoLean.Math.Big.IntParse
import GoDiff.Math.Bits.Tuple

open GoLean.Math.Big.IntParse

private def wire (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def showValue (v : Option Int) : String :=
  v.map toString |>.getD "-"

def main : IO Unit := runTuple fun row => do
  let base :: raw := row | throw (IO.userError "expected base and bytes")
  let base := base.toNat
  let bytes := raw.map Int.toNat
  let (negative, err, rest) := scanSign bytes
  let natural := natScan base bytes
  let signed := intScan base bytes
  let (fromScanner, ending) := setFromScanner base bytes
  return String.intercalate "|" [
    s!"{negative}:{err}:{wire rest}",
    s!"{natural.value}:{natural.base}:{natural.count}:{natural.error}:{wire natural.remaining}",
    s!"{showValue signed.value}:{signed.base}:{signed.error}:{wire signed.remaining}",
    s!"{showValue fromScanner}:{wire ending}",
    showValue (setString base bytes)]
