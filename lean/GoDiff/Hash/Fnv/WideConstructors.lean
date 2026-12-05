import GoLean.Hash.Fnv.WideConstructors

open GoLean.Hash.Fnv.WideConstructors

def main : IO Unit := do
  IO.println new64.toNat
  IO.println new64a.toNat
  IO.println (new128.1.toNat * 2^64 + new128.2.toNat)
  IO.println (new128a.1.toNat * 2^64 + new128a.2.toNat)
