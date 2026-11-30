import GoLean.Encoding.Json.ExportDecoder

def main : IO Unit := do
  for owner in [none, some 0, some 1] do
    match GoLean.Encoding.Json.exportDecoder owner with
    | .error _ => IO.println "panic"
    | .ok id => IO.println id
