package test

import (
	"bytes"
	"encoding/json"
	"testing"

	"market/shared/logger"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggerAddsSourceFrame(t *testing.T) {
	var output bytes.Buffer
	log := logger.New(&output, "customers")

	log.Info("customer created", logger.KeyOperation, "customers.create")

	var entry map[string]any
	require.NoError(t, json.Unmarshal(output.Bytes(), &entry))
	assert.Equal(t, "customers", entry[logger.KeyService])
	assert.Equal(t, "customers.create", entry[logger.KeyOperation])
	source, ok := entry[logger.KeySource].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "source_frame_test.go", source[logger.KeyFile])
	assert.Contains(t, source[logger.KeyFunction], "TestLoggerAddsSourceFrame")
	assert.Positive(t, source[logger.KeyLine])
}
