import GoLean.Hash.Adler32.Update

namespace GoLean.Compress.Zlib

private def levelFlag (level : Int) : Nat :=
  if level == -2 || level == 0 || level == 1 then 0
  else if level ≥ 2 && level ≤ 5 then 64
  else if level == 6 || level == -1 then 128
  else 192

def headerFlag (level : Int) (dict : Bool) : Nat :=
  let initial := levelFlag level + if dict then 32 else 0
  initial + (31 - (120*256+initial) % 31)

private def checksumBytes (dict : List UInt8) : List Nat :=
  let word := GoLean.Hash.Adler32.checksum dict
  (List.range 4).map fun i => (word.toNat >>> (8*(3-i))) % 256

structure HeaderResult where
  scratch : List Nat
  calls : List (List Nat)
  failed : Bool
  compressor : Bool
  digest : Bool
  wroteHeader : Bool

/-- Go 1.27.0 compress/zlib/writer.go:105–151. Compressor construction
is projected as presence for supported levels; the sink uses a scripted error. -/
def writeHeader (level : Int) (dict : Option (List UInt8)) (initial : List Nat)
    (hasCompressor hasDigest : Bool) (write : Nat → List Nat → Bool) : HeaderResult :=
  let header := [120,headerFlag level dict.isSome]
  let scratch := header ++ initial.drop 2
  if write 0 header then ⟨scratch,[header],true,hasCompressor,hasDigest,true⟩
  else
    match dict with
    | none => ⟨scratch,[header],false,true,hasDigest || !hasCompressor,true⟩
    | some data =>
      let sum := checksumBytes data
      let failed := write 1 sum
      ⟨sum,[header,sum],failed,hasCompressor || !failed,
        hasDigest || (!hasCompressor && !failed),true⟩

theorem headerFlag_mod31 (level : Int) (dict : Bool) :
    (120*256 + headerFlag level dict) % 31 = 0 := by
  unfold headerFlag
  generalize levelFlag level + (if dict = true then 32 else 0) = initial
  change (120*256 + (initial + (31 - (120*256+initial) % 31))) % 31 = 0
  omega

theorem writeHeader_first_failure (level : Int) (dict : Option (List UInt8))
    (initial : List Nat) (compressor digest : Bool) (write : Nat → List Nat → Bool)
    (failed : write 0 [120,headerFlag level dict.isSome] = true) :
    writeHeader level dict initial compressor digest write =
      ⟨[120,headerFlag level dict.isSome] ++ initial.drop 2,
        [[120,headerFlag level dict.isSome]],true,compressor,digest,true⟩ := by
  simp [writeHeader, failed]

end GoLean.Compress.Zlib
