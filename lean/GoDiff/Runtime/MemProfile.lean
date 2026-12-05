import GoLean.Runtime.MemProfile

open GoLean.Runtime.MemProfile

private def parseSite (item : String) : IO Site :=
  match item.splitOn "," with
  | allocB :: freeB :: allocO :: freeO :: slots =>
    if slots.length != 32 then throw (IO.userError s!"bad PC slot count: {item}")
    else pure ⟨allocB.toInt!, freeB.toInt!, allocO.toNat!, freeO.toNat!, slots.map String.toNat!⟩
  | _ => throw (IO.userError s!"bad profile site: {item}")

private def renderSite (site : Site) : String :=
  String.intercalate "," ([toString site.allocBytes, toString site.freeBytes,
    toString site.allocObjects, toString site.freeObjects] ++ site.slots.map toString)

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match row.trimAsciiEnd.toString.splitOn " " with
    | all :: capacity :: raw =>
      let sites ← raw.mapM parseSite
      let (count, ok, written) := memProfile (all == "true") capacity.toNat! sites
      let fields := written.map renderSite
      output.putStrLn (String.intercalate " " (s!"{count}" :: s!"{ok}" :: fields))
    | _ => throw (IO.userError s!"bad profile row: {row}")
