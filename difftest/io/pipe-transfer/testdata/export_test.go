package io

func GoLeanPrivatePipeRead(reader *PipeReader, data []byte) (int, error) {
	return reader.pipe.read(data)
}

func GoLeanPrivatePipeWrite(writer *PipeWriter, data []byte) (int, error) {
	return writer.r.pipe.write(data)
}
