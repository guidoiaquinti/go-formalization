import GoLean.Encoding.Json.ExportCapability

def main : IO Unit := do
  for provided in [some 0, none, some 1] do
    match GoLean.Encoding.Json.exportCapability 0 provided with
    | .ok _ => IO.println "ok"
    | .error err => IO.println err
