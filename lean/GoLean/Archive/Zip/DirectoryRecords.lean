import Init.Data.BitVec.Basic

namespace GoLean.Archive.Zip

-- Go 1.27.0 src/archive/zip/reader.go:626–690. Byte inputs represent
-- octets. A read script supplies the buffer writes and error independently.

def directoryRecordWord (bytes : Array Nat) (start width : Nat) : Nat :=
  (List.range width).foldl (fun word i => word + bytes[start + i]! * 256 ^ i) 0

-- The caller gives the bytes written into the zero-initialized read buffer.
def directoryRecordBuffer (size : Nat) (written : List Nat) : Array Nat :=
  ((written.take size) ++ List.replicate (size - written.length) 0).toArray

def findSignatureCandidates (bytes : Array Nat) : List Nat → Int
  | [] => -1
  | i :: rest =>
    if directoryRecordWord bytes i 4 == 0x06054b50 then
      if i + 22 + directoryRecordWord bytes (i + 20) 2 ≤ bytes.size then i else -1
    else findSignatureCandidates bytes rest

def findSignatureInBlock (bytes : Array Nat) : Int :=
  findSignatureCandidates bytes (List.range (bytes.size + 1 - 22)).reverse

def directory64LocatorOffset (endOffset : BitVec 64) : Int :=
  (endOffset - 20).toInt

def findDirectory64End (endOffset : BitVec 64) (written : List Nat) (readError : Nat) :
    Option Int × Int × Nat :=
  let offset := directory64LocatorOffset endOffset
  if offset < 0 then (none, -1, 0)
  else if readError != 0 then (some offset, -1, readError)
  else
    let bytes := directoryRecordBuffer 20 written
    let result :=
      if directoryRecordWord bytes 0 4 == 0x07064b50 &&
        directoryRecordWord bytes 4 4 == 0 && directoryRecordWord bytes 16 4 == 1 then
        (BitVec.ofNat 64 (directoryRecordWord bytes 8 8)).toInt
      else -1
    (some offset, result, 0)

inductive Directory64EndResult where
  | readError (code : Nat)
  | format
  | nilReceiver
  | fields (values : List Nat)

def readDirectory64End (hasDirectory : Bool) (written : List Nat) (readError : Nat) :
    Directory64EndResult :=
  if readError != 0 then .readError readError
  else
    let bytes := directoryRecordBuffer 56 written
    if directoryRecordWord bytes 0 4 != 0x06064b50 then .format
    else if !hasDirectory then .nilReceiver
    else .fields ([16, 20].map (fun i => directoryRecordWord bytes i 4) ++
      [24, 32, 40, 48].map (fun i => directoryRecordWord bytes i 8))

theorem findSignatureInBlock_short (bytes : Array Nat) (short : bytes.size < 22) :
    findSignatureInBlock bytes = -1 := by
  simp [findSignatureInBlock, show bytes.size + 1 - 22 = 0 by omega, findSignatureCandidates]

theorem findDirectory64End_skips (offset : BitVec 64) (written : List Nat) (err : Nat)
    (negative : directory64LocatorOffset offset < 0) :
    findDirectory64End offset written err = (none, -1, 0) := by
  simp [findDirectory64End, negative]

theorem readDirectory64End_forwards (target : Bool) (written : List Nat) (err : Nat)
    (failed : err ≠ 0) :
    readDirectory64End target written err = .readError err := by
  simp [readDirectory64End, failed]

theorem findSignatureInBlock_terminal (bytes : Array Nat) (long : 22 ≤ bytes.size)
    (signature : directoryRecordWord bytes (bytes.size - 22) 4 = 0x06054b50)
    (comment : directoryRecordWord bytes (bytes.size - 22 + 20) 2 = 0) :
    findSignatureInBlock bytes = Int.ofNat (bytes.size - 22) := by
  have count : bytes.size + 1 - 22 = (bytes.size - 22) + 1 := by omega
  simp [findSignatureInBlock, count, List.range_succ, findSignatureCandidates, signature,
    comment, show bytes.size - 22 + 22 ≤ bytes.size by omega]

theorem findDirectory64End_decodes (endOffset : BitVec 64) (written : List Nat)
    (offset : 0 ≤ directory64LocatorOffset endOffset)
    (signature : directoryRecordWord (directoryRecordBuffer 20 written) 0 4 = 0x07064b50)
    (disk : directoryRecordWord (directoryRecordBuffer 20 written) 4 4 = 0)
    (disks : directoryRecordWord (directoryRecordBuffer 20 written) 16 4 = 1) :
    findDirectory64End endOffset written 0 =
      (some (directory64LocatorOffset endOffset),
        (BitVec.ofNat 64 (directoryRecordWord (directoryRecordBuffer 20 written) 8 8)).toInt, 0) := by
  simp [findDirectory64End, offset, signature, disk, disks]

theorem readDirectory64End_badSignature (written : List Nat)
    (invalid : directoryRecordWord (directoryRecordBuffer 56 written) 0 4 ≠ 0x06064b50)
    (target : Bool) :
    readDirectory64End target written 0 = .format := by
  simp [readDirectory64End, invalid]

theorem findSignatureInBlock_terminalTruncated (bytes : Array Nat) (long : 22 ≤ bytes.size)
    (signature : directoryRecordWord bytes (bytes.size - 22) 4 = 0x06054b50)
    (comment : 0 < directoryRecordWord bytes (bytes.size - 22 + 20) 2) :
    findSignatureInBlock bytes = -1 := by
  have count : bytes.size + 1 - 22 = (bytes.size - 22) + 1 := by omega
  have truncated : ¬ (bytes.size - 22) + 22 +
      directoryRecordWord bytes (bytes.size - 22 + 20) 2 ≤ bytes.size := by omega
  simp [findSignatureInBlock, count, List.range_succ, findSignatureCandidates, signature,
    truncated]

theorem readDirectory64End_decodes (written : List Nat)
    (signature : directoryRecordWord (directoryRecordBuffer 56 written) 0 4 = 0x06064b50) :
    readDirectory64End true written 0 =
      .fields ([16, 20].map (fun i => directoryRecordWord (directoryRecordBuffer 56 written) i 4) ++
        [24, 32, 40, 48].map (fun i => directoryRecordWord (directoryRecordBuffer 56 written) i 8)) := by
  simp [readDirectory64End, signature]

end GoLean.Archive.Zip
