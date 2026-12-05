import GoDiff.Math.Bits.Tuple
import GoLean.Archive.Tar.BlockFormat

open GoLean.Archive.Tar

private def stamp (bytes : List Nat) (offset : Nat) (contents : List Nat) : List Nat :=
  bytes.take offset ++ contents ++ bytes.drop (offset + contents.length)

private def header (seed : Nat) (kind : Int) : List Nat :=
  let bytes := List.replicate 512 0
  let name := (List.range 8).map (fun i => 97 + (seed / 26 ^ i) % 26) ++ [195, 169]
  let field := [48, 48, 48, 48, 48, 48, 48, 0]
  let bytes := stamp (stamp (stamp (stamp bytes 0 name) 100 [48, 48, 48, 48, 54, 52, 52, 0]) 108 field) 116 field
  let numeric := [48, 48, 48, 48, 48, 48, 48, 48, 48, 48, 48, 0]
  let bytes := stamp (stamp (stamp bytes 124 numeric) 136 numeric) 156 [48]
  if kind == 1 then stamp (stamp bytes 257 [117, 115, 116, 97, 114, 32]) 263 [32, 0]
  else if kind == 2 then stamp (stamp bytes 257 [117, 115, 116, 97, 114, 0]) 263 [48, 48]
  else if kind == 3 then stamp (stamp (stamp bytes 257 [117, 115, 116, 97, 114, 0]) 263 [48, 48]) 508 [116, 97, 114, 0]
  else if kind == 4 then stamp (stamp bytes 257 [117, 115, 116, 97, 114, 32]) 263 [48, 48]
  else bytes

private def render (bytes : List Nat) : String :=
  let view := bytes.drop 148 |>.take 8
  let magic := bytes.drop 257 |>.take 8
  let trailer := bytes.drop 508
  String.intercalate "," ((view ++ magic ++ trailer).map toString)

def main : IO Unit := runTuple fun row => do
  let [width, seed, kind, checksum, flags] := row | throw (IO.userError "expected tar format profile")
  let bits := width.toNat
  let bytes := header seed.toNat kind
  let (u, s) := blockComputeChecksum bytes
  let sum := if checksum == 0 then s else if checksum == 1 then (u : Int) else (u : Int) + 1
  let bytes := stamp bytes 148 ((formatOctal bits 7 sum).bytes ++ [32])
  let initial := blockGetFormat bytes
  let mask := BitVec.ofInt bits flags
  return match blockSetFormat bits bytes mask with
  | none => s!"{initial} | invalid"
  | some updated => s!"{initial} | {blockGetFormat updated} | {render updated}"
