package docgen

// grpcService names one service to document: the proto file in the proto
// directory that declares it, and the service name.
type grpcService struct{ File, Name string }

// grpcServiceInfo is what the index page needs to know about a rendered service.
type grpcServiceInfo struct{ Name, File, Summary string }

type grpcSection struct{}

func (grpcSection) Name() string                  { return "grpc" }
func (grpcSection) Owns() []string                { return []string{"content/reference/grpc"} }
func (grpcSection) Render(Inputs) ([]File, error) { return nil, errGRPCNotImplemented }

func grpcSlug(name string) string { return "" }

func renderGRPCServices(protoDir string, services []grpcService) ([]File, []grpcServiceInfo, error) {
	return nil, nil, errGRPCNotImplemented
}

func checkServiceParity(protoDir, fileA, fileB, service string) error { return errGRPCNotImplemented }
