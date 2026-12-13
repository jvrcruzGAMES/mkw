// Package globalcounter implements nn.npln.globalcounter.v1.GlobalCounterService.
package globalcounter

import (
	"context"

	gcv1 "github.com/jvrcruzGAMES/mkw/gen/npln/globalcounter/v1"
	"github.com/jvrcruzGAMES/mkw/npln/names"
)

// Service implements gcv1.GlobalCounterServiceServer.
type Service struct {
	gcv1.UnimplementedGlobalCounterServiceServer
	names names.Builder
}

// New creates a new GlobalCounterService.
func New(nb names.Builder) *Service {
	return &Service{names: nb}
}
