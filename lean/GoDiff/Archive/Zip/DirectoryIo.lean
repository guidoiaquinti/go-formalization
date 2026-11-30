import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Zip.DirectoryIo

open GoLean.Archive.Zip

private def cells (data : List UInt8) : String :=
  String.intercalate "," (data.map (toString ∘ UInt8.toNat))

private def describe : Option DirectoryIOError → String
  | none => "ok"
  | some .eof => "eof"
  | some .nilAccess => "nil"
  | some .callbackPanic => "callback"
  | some (.stored n) => s!"stored:{n}"
  | some (.plain msg) => "plain:" ++ cells msg
  | some (.path op path msg) => s!"path:{cells op}:{cells path}:{cells msg}"

private def parseEntries (i : Nat) : Nat → List Int → IO (List DirectoryEntry)
  | 0, [] => pure []
  | 0, _ => throw (IO.userError "extra entry bytes")
  | n+1, flags :: len :: headerLen :: raw => do
    let name := (raw.take len.toNat).map (UInt8.ofNat ∘ Int.toNat)
    let remain := raw.drop len.toNat
    let header := (remain.take headerLen.toNat).map (UInt8.ofNat ∘ Int.toNat)
    let bits := flags.toNat
    let entry : StatEntry := ⟨i, name, bits % 2 == 1, bits / 2 % 2 == 1,
      if bits / 4 % 2 == 1 then some i else none⟩
    return ⟨entry, header⟩ :: (← parseEntries (i+1) n (remain.drop headerLen.toNat))
  | _, _ => throw (IO.userError "missing entry fields")

private def listResult (result : (Option (List (Bool × Nat)) × Option DirectoryIOError) × Nat) :
    String :=
  let ((entries, err), offset) := result
  let text := entries.map (fun rows => String.intercalate "," (rows.map fun (dir, id) =>
    s!"{if dir then "d" else "h"}{id}")) |>.getD "none"
  s!"{text}:{offset}:{describe err}"

def main : IO Unit := runTuple fun row => do
  let tag :: size :: pathLen :: offset :: count :: fileCount :: rest := row |
    throw (IO.userError "expected configuration, byte length and directory state")
  let path := (rest.take pathLen.toNat).map (UInt8.ofNat ∘ Int.toNat)
  let files ← parseEntries 0 fileCount.toNat (rest.drop pathLen.toNat)
  let receiver := tag.toNat % 3
  let closeMode := tag.toNat / 3 % 4
  let dirReader := if receiver == 0 then none else some (if receiver == 1 then none else some 1)
  let close : Option (Except Unit (Option Nat)) := match closeMode with
    | 0 => some (.ok none)
    | 1 => some (.ok (some 1))
    | 2 => some (.error ())
    | _ => none
  let first := openDirReadDir path files offset.toNat count
  let second := openDirReadDir path files first.2 count
  let (result, calls) := checksumReaderClose close
  return s!"{describe (dirReaderRead dirReader).2}|{describe (dirReaderClose (receiver != 0))}|{describe (dirWriterWrite size.toNat).2}|{describe result}:{calls}|{describe (openDirClose (receiver != 0))}|{describe (openDirRead (if receiver == 0 then none else some path)).2}|{listResult first}|{listResult second}"
