package usecase_test

import "github.com/bibimoni/travel-planner/workspace/server/internal/service"

var noCovers = service.NewCoverService(nil, "/storage", service.AvatarConfig{})
