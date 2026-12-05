import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.ReadHeader

open GoLean.Archive.Tar

private def renderBytes (bytes : List Nat) : String :=
  String.intercalate "," (bytes.map toString)

private def timeText : Option Int → String
  | none => "-"
  | some value => toString value

private def fieldText (h : ReadHeaderFields) : String :=
  s!"[{renderBytes h.name}]:[{renderBytes h.link}]:{h.flag}:{h.size}:{h.mode}:{h.uid}:{h.gid}:{h.mtime}:{h.format}:[{renderBytes h.user}]:[{renderBytes h.group}]:{h.major}:{h.minor}:{timeText h.access}:{timeText h.change}"

private def fill : List Int → Array Nat → IO (Array Nat)
  | [], bytes => pure bytes
  | i :: b :: rest, bytes => fill rest (bytes.set! i.toNat b.toNat)
  | _, _ => throw (IO.userError "incomplete header byte pair")

def main : IO Unit := runTuple fun row => do
  let length :: failure :: old :: pairs := row | throw (IO.userError "expected tar header read profile")
  let bytes ← fill pairs (Array.replicate length.toNat 0)
  let out := readerReadHeader bytes.toList (List.replicate 512 old.toNat)
    (if failure < 0 then none else some failure.toNat)
  let summary := out.buffer.zipIdx.foldl (fun (sum, weighted) (b, i) => (sum + b, weighted + (i+1)*b)) (0, 0)
  return s!"{out.status}:{out.consumed}:{summary.1}:{summary.2}:{(out.value.map fieldText).getD "-"}"
