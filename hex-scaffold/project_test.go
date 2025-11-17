package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestModifyFeatureModuleContent(t *testing.T) {
	const testContet = `package features
import (
		"github.com/sideDesert/go-hex/internal/features/user"
		"go.uber.org/fx"
)

var Module = fx.Module(
	"features",
	user.Module,
)
`

	const expectedContent = `package features
import (
		"github.com/sideDesert/go-hex/internal/features/user"
		"github.com/sideDesert/go-hex/internal/features/testFeature"
		"go.uber.org/fx"
)

var Module = fx.Module(
	"features",
	user.Module,
	testFeature.Module,
)`

	got := modifyFeatureModuleContent(testContet, "testFeature")
	assert.Equal(t, expectedContent, got, "Edited Content should be equal")
}

func TestModifyFeatureModuleFile(t *testing.T) {
	const filePath = "./test-module.txt"
	const featureName = "testFeature"
	err := modifyFeatureModuleFile(filePath, featureName)
	assert.Nil(t, err)
}

func TestIncrementBuild(t *testing.T) {
	IncrementBuild()
}
