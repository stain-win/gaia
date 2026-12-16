package docgen

import (
	"errors"

	"google.golang.org/protobuf/reflect/protoreflect"
)

var errGRPCNotImplemented = errors.New("not implemented")

func loadProtoFile(protoDir, name string) (protoreflect.FileDescriptor, error) {
	return nil, errGRPCNotImplemented
}

func docComment(fd protoreflect.FileDescriptor, d protoreflect.Descriptor) string { return "" }
