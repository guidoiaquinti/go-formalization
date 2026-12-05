namespace GoLean.Go.Doc.Comment

/-- Go 1.27.0, src/go/doc/comment/parse.go:1059–1071.
Each comparison uses the original bytes with no normalization. -/
def isScheme (input : List UInt8) : Bool :=
  input == "file".toUTF8.data.toList ||
  input == "ftp".toUTF8.data.toList ||
  input == "gopher".toUTF8.data.toList ||
  input == "http".toUTF8.data.toList ||
  input == "https".toUTF8.data.toList ||
  input == "mailto".toUTF8.data.toList ||
  input == "nntp".toUTF8.data.toList

theorem isScheme_spec (input : List UInt8) :
    isScheme input = true ↔
      input ∈ ["file", "ftp", "gopher", "http", "https", "mailto", "nntp"].map
        (fun name : String => name.toUTF8.data.toList) := by
  simp [isScheme, or_assoc]

end GoLean.Go.Doc.Comment
