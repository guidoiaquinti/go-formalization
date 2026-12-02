import GoLean.Crypto.Md5.New

open GoLean.Crypto.Md5

def main : IO Unit := do
  let words := String.intercalate "," (md5New.words.map (fun word => toString word.toNat))
  let scratch := String.intercalate "," (md5New.scratch.map (fun byte => toString byte.toNat))
  IO.println s!"{words}|{md5New.buffered}|{md5New.length.toNat}|{scratch}"
