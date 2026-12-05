import GoLean.Runtime.FuncMetadata

open GoLean.Runtime.FuncMetadata

def main : IO Unit := do
  let input ← IO.getStdin
  let output ← IO.getStdout
  repeat
    let row ← input.getLine
    if row.isEmpty then break
    match (row.trimAsciiEnd.toString.splitOn "\t") with
    | ["nil"] =>
      output.putStrLn s!"{(entry none).map toString |>.getD "panic"}\t{name none}\t{if (fileLine none 0).isNone then "panic" else "value"}"
    | [e, n, p, f, l, q, g, m] =>
      let address := e.toNat!
      let pc := p.toNat!
      let next := q.toNat!
      let descriptor : Descriptor := {
        entry := address
        name := n
        positions := [(pc, f, l.toNat!), (next, g, m.toNat!)]
      }
      let d := some descriptor
      let pos (k : Nat) :=
        match fileLine d k with
        | some (file, line) => s!"{file}:{line}"
        | none => "missing"
      output.putStrLn s!"{(entry d).getD 0}\t{name d}\t{pos pc}\t{pos next}"
    | _ => throw (IO.userError s!"invalid metadata row: {row}")
