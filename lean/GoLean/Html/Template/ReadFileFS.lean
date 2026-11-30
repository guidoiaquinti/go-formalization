namespace GoLean.Html.Template

private def fileBase (file : List Nat) : List Nat :=
  if file.isEmpty then [46]
  else
    let stripped := file.reverse.dropWhile (· == 47)
    if stripped.isEmpty then [47]
    else (stripped.takeWhile (· != 47)).reverse

-- https://github.com/golang/go/blob/go1.27.0/src/html/template/template.go#L527-L533
-- https://github.com/golang/go/blob/go1.27.0/src/path/path.go#L192-L209
-- The read callback represents the delegated fs.ReadFile operation.
def readFileFS (read : List Nat → α) (file : List Nat) : List Nat × α :=
  (fileBase file, read file)

theorem readFileFS_forwards (read : List Nat → α) (file : List Nat) :
    (readFileFS read file).2 = read file := rfl

theorem readFileFS_empty (read : List Nat → α) :
    readFileFS read [] = ([46], read []) := rfl

end GoLean.Html.Template
