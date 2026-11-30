import GoLean.Encoding.Json.ExportEncoder

def main : IO Unit := do
  for owner in [none, some 0, some 1] do
    match GoLean.Encoding.Json.exportEncoder owner with
    | .error _ => IO.println "panic"
    | .ok id => IO.println id
