// Tests in this file are run in the DA PR pipeline
package test

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// DA solution directories
const standardDaTerraformDir = "solutions/mock-da"
const quickstartDaTerraformDir = "solutions/mock-da-quickstart"

func TestRunStandardDaConsistency(t *testing.T) {
	t.Parallel()

	options := setupOptions(t, "mock-da-std", standardDaTerraformDir)

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}

func TestRunQuickstartDaConsistency(t *testing.T) {
	t.Parallel()

	options := setupOptions(t, "mock-da-qs", quickstartDaTerraformDir)

	output, err := options.RunTestConsistency()
	assert.Nil(t, err, "This should not have errored")
	assert.NotNil(t, output, "Expected some output")
}

func TestRunUpgradeExample(t *testing.T) {
	// temporary skip to avoid error (Inconsistent dependency lock file)
	t.Skip()
	t.Parallel()

	options := setupOptions(t, "mock-da-upg", standardDaTerraformDir)

	output, err := options.RunTestUpgrade()
	if !options.UpgradeTestSkipped {
		assert.Nil(t, err, "This should not have errored")
		assert.NotNil(t, output, "Expected some output")
	}
}
