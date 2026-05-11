package testcontainer

import (
	"context"

	"github.com/moby/moby/api/types/container"
	"github.com/testcontainers/testcontainers-go"
)

type testContainer struct {
	testcontainers.Container
}

func New(ctx context.Context, image string, opts ...testContainerOption) (*testContainer, error) {
	req := testcontainers.ContainerRequest{
		Image: image,
		HostConfigModifier: func(hc *container.HostConfig) {
			hc.AutoRemove = false
		},
	}

	for _, opt := range opts {
		opt(&req)
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		return nil, err
	}

	return &testContainer{Container: container}, nil
}
