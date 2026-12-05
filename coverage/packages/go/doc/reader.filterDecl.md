# Independent review of `go/doc.reader.filterDecl`

**Verdict: FAITHFUL**

Evidence SHA-256: `a469ba464469885baf7a2acaf1ea66cb14ac23b1676e53db979fa984abaa3384`

The pinned source distinguishes general declarations, function declarations, and other declaration types. The model passes the constant flag to the list filter, preserves its projected effects, and installs the new length only after a normal return. A function name is classified by the first decoded rune. The theorems also cover nil pointers of the handled types, absent function names, and the default drop. Nested AST mutations beyond the list projection and panic payloads remain outside scope. [Model](../../../lean/GoLean/Go/Doc/FilterDecl.lean)

Pinned Go 1.27.0 on darwin/arm64 agreed with Lean on 12 fixed and 60,000 randomized profiles using PCG seeds 17, 2718, and 65537, stream 0. The independent control confirms that a surviving implicit constant retains its copied type and original slice backing, and rejects substituting `token.VAR` for the general declaration's token. It also checks that a later panic preserves the original slice header and earlier compaction, and distinguishes uppercase from lowercase non-ASCII first runes. [Comparison](../../../difftest/go/doc/filter-decl/check.go) · [Reviewer control](../../../difftest/go/doc/filter-decl/review/main.go)
