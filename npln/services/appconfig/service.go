// Package appconfig implements nn.npln.appconfig.v1.Appconfig.
package appconfig

import (
	"context"

	appconfigv1 "github.com/jvrcruzGAMES/mkw/gen/npln/appconfig/v1"
	"github.com/jvrcruzGAMES/mkw/npln/names"
)

// Service implements appconfigv1.AppconfigServer.
type Service struct {
	appconfigv1.UnimplementedAppconfigServer
	names names.Builder
}

// New creates a new Appconfig service.
func New(nb names.Builder) *Service {
	return &Service{names: nb}
}

var _ = context.Background
