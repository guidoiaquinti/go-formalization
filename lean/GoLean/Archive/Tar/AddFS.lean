namespace GoLean.Archive.Tar

/-- Bounded filesystems and a byte-budgeted archive sink. Each entry has a
single ordinary USTAR header and a bounded payload. -/
structure AddFSProfile where
  mask : Nat
  fault : Nat
  budget : Nat
  firstSize : Nat
  lastSize : Nat
  variant : Nat

private structure Entry where
  name : String
  kind : Nat
  size : Nat
  mode : Nat
  link : String
  byte : Nat

private structure Output where
  length : Nat := 0
  padding : Nat := 0
  pending : Nat := 0
  reply : String := "ok"
  entries : List String := []

private def emit (budget requested : Nat) (s : Output) : Output :=
  let written := min requested (budget - s.length)
  { s with length := s.length + written, reply := if written < requested then "sink" else "ok" }

private def describe (e : Entry) : String :=
  s!"{e.name}:{e.kind}:{e.size}:{e.mode}:{e.link}:{e.size * e.byte}"

private def addEntry (budget : Nat) (e : Entry) (openFault : Bool) (s : Output) : Output :=
  let s := emit budget s.padding s
  if s.reply ≠ "ok" then s else
  let s := emit budget 512 { s with padding := 0 }
  if s.reply ≠ "ok" then s else
  let s := { s with padding := (512 - e.size % 512) % 512, pending := e.size }
  if openFault then
    { s with reply := "open", entries := if e.size == 0 then s.entries ++ [describe e] else s.entries }
  else
    let s := emit budget e.size s
    if s.reply ≠ "ok" then s else { s with pending := 0, entries := s.entries ++ [describe e] }

private def stop (status : String) (s : Output) : Output := { s with reply := status }

/-- Go 1.27.0, src/archive/tar/writer.go:406–449. The root is skipped;
WalkDir supplies the children lexically. A non-sink error ends the walk but
permits Close to use the state left by the completed or partially opened entry. -/
def writerAddFS (p : AddFSProfile) : String × Nat × String × Nat × List String := Id.run do
  let mut s : Output := {}
  if p.fault == 1 then
    s := stop "walk" s
  if p.mask % 2 == 1 && s.reply == "ok" then
    s := addEntry p.budget ⟨"a/", 53, 0, 493, "", 0⟩ false s
    if s.reply == "ok" then
      if p.fault == 2 then
        s := stop "walk" s
      else
        s := addEntry p.budget ⟨"a/f", 48, p.firstSize, 384 + p.variant, "", 65⟩ (p.fault == 3) s
      if s.reply == "ok" then
        if p.fault == 4 then s := stop "link" s
        else
          let target := if p.variant % 2 == 0 then "f" else "../z"
          s := addEntry p.budget ⟨"a/l", 50, 0, 511, target, 0⟩ false s
  if (p.mask / 2) % 2 == 1 && s.reply == "ok" then
    if p.fault == 5 then s := stop "type" s
    else s := addEntry p.budget ⟨"z", 48, p.lastSize, 416 + p.variant, "", 66⟩ false s
  let closed :=
    if s.reply == "sink" then s
    else if s.pending > 0 then stop "missed" s
    else
      let flushed := emit p.budget s.padding s
      if flushed.reply == "sink" then flushed else emit p.budget 1024 flushed
  return (s.reply, s.length, closed.reply, closed.length, s.entries)

theorem writerAddFS_empty : writerAddFS ⟨0, 0, 1024, 0, 0, 0⟩ =
    ("ok", 0, "ok", 1024, []) := by decide

end GoLean.Archive.Tar
