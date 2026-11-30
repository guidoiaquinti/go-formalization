namespace GoLean.Archive.Zip

private def uint16At (header : List (BitVec 8)) (offset : Nat) : Nat :=
  (header[offset]?.getD 0).toNat + 256 * (header[offset + 1]?.getD 0).toNat

inductive DataOffsetError where
  | read
  | format
  deriving BEq

/-- The supplied header is the zero-initialized 30-byte buffer after the one
    ReaderAt call. The ReaderAt error is represented by a failure token. -/
def fileFindBodyOffset (header : List (BitVec 8))
    (readFailed : Bool) : Except DataOffsetError Nat :=
  if readFailed then .error .read
  else if header.take 4 = [80, 75, 3, 4] then
    let filenameLen := uint16At header 26
    let extraLen := uint16At header 28
    .ok (30 + filenameLen + extraLen)
  else .error .format

def fileDataOffset (headerOffset : BitVec 64) (header : List (BitVec 8))
    (readFailed : Bool) : Except DataOffsetError (BitVec 64) :=
  match fileFindBodyOffset header readFailed with
  | .error err => .error err
  | .ok offset => .ok (headerOffset + BitVec.ofNat 64 offset)

theorem fileFindBodyOffset_readFailure (header : List (BitVec 8)) :
    fileFindBodyOffset header true = .error .read := rfl

theorem fileFindBodyOffset_wrongSignature (header : List (BitVec 8))
    (wrong : header.take 4 ≠ [80, 75, 3, 4]) :
    fileFindBodyOffset header false = .error .format := by
  simpa [fileFindBodyOffset] using wrong

theorem fileFindBodyOffset_fields (header : List (BitVec 8))
    (valid : header.take 4 = [80, 75, 3, 4])
    (nameLo nameHi extraLo extraHi : BitVec 8)
    (nlo : header[26]? = some nameLo) (nhi : header[27]? = some nameHi)
    (elo : header[28]? = some extraLo) (ehi : header[29]? = some extraHi) :
    fileFindBodyOffset header false =
      .ok (30 + (nameLo.toNat + 256 * nameHi.toNat) + (extraLo.toNat + 256 * extraHi.toNat)) := by
  simp [fileFindBodyOffset, valid, uint16At, nlo, nhi, elo, ehi]

theorem fileDataOffset_readFailure (headerOffset : BitVec 64) (header : List (BitVec 8)) :
    fileDataOffset headerOffset header true = .error .read := rfl

theorem fileDataOffset_wrongSignature (headerOffset : BitVec 64) (header : List (BitVec 8))
    (wrong : header.take 4 ≠ [80, 75, 3, 4]) :
    fileDataOffset headerOffset header false = .error .format := by
  simp [fileDataOffset, fileFindBodyOffset_wrongSignature header wrong]

theorem fileDataOffset_fields (headerOffset : BitVec 64) (header : List (BitVec 8))
    (valid : header.take 4 = [80, 75, 3, 4])
    (nameLo nameHi extraLo extraHi : BitVec 8)
    (nlo : header[26]? = some nameLo) (nhi : header[27]? = some nameHi)
    (elo : header[28]? = some extraLo) (ehi : header[29]? = some extraHi) :
    fileDataOffset headerOffset header false =
      .ok (headerOffset + BitVec.ofNat 64
        (30 + (nameLo.toNat + 256 * nameHi.toNat) + (extraLo.toNat + 256 * extraHi.toNat))) := by
  simp [fileDataOffset, fileFindBodyOffset_fields header valid nameLo nameHi extraLo extraHi nlo nhi elo ehi]

end GoLean.Archive.Zip
