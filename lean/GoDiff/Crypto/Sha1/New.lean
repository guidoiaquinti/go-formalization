import GoLean.Crypto.Sha1.New

open GoLean.Crypto.Sha1

def main : IO Unit := do
  let words := String.intercalate "," (sha1New.words.map (fun word => toString word.toNat))
  let scratch := String.intercalate "," (sha1New.scratch.map (fun byte => toString byte.toNat))
  IO.println s!"{words}|{sha1New.buffered}|{sha1New.length.toNat}|{scratch}"
