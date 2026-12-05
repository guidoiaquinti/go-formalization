import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.V7Template

open GoLean.Archive.Tar

private def fnv (bytes : List Nat) : UInt64 :=
  bytes.foldl (fun (h : UInt64) b => (h ^^^ b.toUInt64) * 1099511628211) 14695981039346656037

private def call (e : V7Call) : String :=
  let arg := match e.value with
    | .text data => s!"s:{data.length}:{fnv data}"
    | .number value => s!"n:{value}"
  s!"{e.offset}:{e.width}:{arg}"

def main : IO Unit := runTuple fun row => do
  let nameLen :: mode :: uid :: gid :: size :: mtime :: major :: minor :: flag :: marker :: panicAt :: input := row
    | throw (IO.userError "expected V7 template fixture")
  let name := (input.take nameLen.toNat).map Int.toNat
  let link := (input.drop nameLen.toNat).map Int.toNat
  let split := match splitUSTARPath name with
    | none => "-"
    | some (p,s) => s!"{p.length}:{fnv p}:{s.length}:{fnv s}"
  let r := writerTemplateV7Plus name link mode uid gid size mtime major minor flag.toNat
    (marker == 1) panicAt.toNat
  return s!"{split} | {r.panicked}:{r.failed}:{fnv r.bytes}[{String.intercalate "," (r.calls.map call)}]"
