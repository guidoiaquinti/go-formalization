import GoLean.Go.Token.Lookup

open GoLean.Go.Token

def main : IO Unit := do
  for (word, token) in keywordTable do
    IO.println s!"{String.ofList (word.map Char.ofNat)} {token}"
