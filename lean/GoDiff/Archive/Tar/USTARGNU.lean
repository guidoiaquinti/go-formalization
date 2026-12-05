import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.USTARGNU

open GoLean.Archive.Tar

private def fnv (bytes : List Nat) : UInt64 :=
  bytes.foldl (fun (h : UInt64) b => (h ^^^ b.toUInt64) * 1099511628211) 14695981039346656037

private def event (e : RawEvent) : String := s!"{e.bytes.length}:{e.count}:{fnv e.bytes}"
private def result (s : RawState) : String :=
  s!"{s.status}:{s.sticky}:{s.remaining}:{s.padding}[{String.intercalate "," (s.events.map event)}]"

private def text (n : Int) (xs : List Int) : String × List Int :=
  (String.ofList ((xs.take n.toNat).map (fun c => Char.ofNat c.toNat)), xs.drop n.toNat)

def main : IO Unit := runTuple fun row => do
  let pending :: pad :: fail :: allowance :: size :: flag :: uid :: mode :: date :: nameLen :: input := row
    | throw (IO.userError "expected USTAR/GNU header fixture")
  let (name, linkBytes) := text nameLen input
  let link := String.ofList (linkBytes.map (fun x => Char.ofNat x.toNat))
  let s : RawState := ⟨pending.toNat, pad.toNat, "ok", "ok", []⟩
  let h : FormatHeader := ⟨name, link, size.toNat, flag.toNat, uid, mode.toNat,
    if date == 0 then none else some (-5), if date == 0 then none else some date⟩
  let (afterName, ustar) := writerWriteUSTARHeader s fail.toNat allowance.toNat h
  let gnu := writerWriteGNUHeader s fail.toNat allowance.toNat h
  return s!"{afterName.length}:{fnv afterName}:{result ustar} | {result gnu}"
