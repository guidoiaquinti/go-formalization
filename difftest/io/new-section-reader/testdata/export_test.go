package io

func GoLeanSectionReaderState(section *SectionReader) (ReaderAt, int64, int64, int64, int64) {
	return section.r, section.base, section.off, section.limit, section.n
}

func GoLeanMoveSectionReader(section *SectionReader, cursor int64) {
	section.off = cursor
}
