namespace GoLean.Archive.Zip

private def le (n width : Nat) : List Nat :=
  (List.range width).map fun i => (n / 256 ^ i) % 256

structure CloseEntry where
  creator : Nat
  version : Nat
  flags : Nat
  method : Nat
  clock : Nat
  date : Nat
  crc : Nat
  compressed : Nat
  uncompressed : Nat
  offset : Nat
  external : Nat
  name : List Nat
  extra : List Nat
  comment : List Nat

private def central (e : CloseEntry) : List Nat × Bool :=
  let max := 0xffffffff
  let large := [e.uncompressed, e.compressed, e.offset].filter (· ≥ max)
  let version := if large.isEmpty then e.version else Nat.max e.version 45
  let extra := if large.isEmpty then e.extra else
    e.extra ++ [1, 0] ++ le (8 * large.length) 2 ++ large.flatMap (le · 8)
  (le 0x02014b50 4 ++ le e.creator 2 ++ le version 2 ++ le e.flags 2 ++
    le e.method 2 ++ le e.clock 2 ++ le e.date 2 ++ le e.crc 4 ++
    le (min max e.compressed) 4 ++ le (min max e.uncompressed) 4 ++
    le e.name.length 2 ++ le extra.length 2 ++ le e.comment.length 2 ++ List.replicate 4 0 ++
    le e.external 4 ++ le (min max e.offset) 4 ++ e.name ++ extra ++ e.comment, !large.isEmpty)

private def footer (offset size records : Nat) (zip64 : Bool) (comment : List Nat) : List Nat :=
  let max := 0xffffffff
  let zip64 := zip64 || records ≥ 0xffff || size ≥ max || offset ≥ max
  let extended := if !zip64 then [] else
    le 0x06064b50 4 ++ le 44 8 ++ le 45 2 ++ le 45 2 ++ List.replicate 8 0 ++
    le records 8 ++ le records 8 ++ le size 8 ++ le offset 8 ++
    le 0x07064b50 4 ++ List.replicate 4 0 ++ le (offset + size) 8 ++ le 1 4
  extended ++ le 0x06054b50 4 ++ List.replicate 4 0 ++
    le (min records 0xffff) 2 ++ le (min records 0xffff) 2 ++
    le (min size max) 4 ++ le (min offset max) 4 ++ le comment.length 2 ++ comment

/-- Go 1.27.0 archive/zip/writer.go:82–228. A live last-file callback is
    projected to its result before central directory output. A scripted
    output sink reports its accepted byte prefix. -/
def writerClose (closed lastActive lastFailure : Bool) (offset : Nat)
    (entries : List CloseEntry) (comment : List Nat) (accepted : Option Nat) :
    Nat × Bool × Bool × List Nat :=
  if lastActive && lastFailure then (1, closed, false, [])
  else if closed then (2, true, lastActive, [])
  else
    let central := entries.map central
    let directory := central.flatMap Prod.fst
    let bytes := directory ++ footer offset directory.length entries.length (central.any Prod.snd) comment
    match accepted with
    | some n => if n < bytes.length then (3, true, lastActive, bytes.take n)
                else (0, true, lastActive, bytes)
    | none => (0, true, lastActive, bytes)

theorem writerClose_lastFailure (closed : Bool) (offset : Nat) (entries : List CloseEntry)
    (comment : List Nat) (accepted : Option Nat) :
    writerClose closed true true offset entries comment accepted = (1, closed, false, []) := rfl

end GoLean.Archive.Zip
