package common_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/thalesfsp/params/v2/common"
)

func TestZeroTimestampsRemainInJSON(t *testing.T) {
	t.Parallel()

	var params common.Common

	body, err := json.Marshal(params)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"createdAt": "0001-01-01T00:00:00Z",
		"deleteAt": "0001-01-01T00:00:00Z",
		"updatedAt": "0001-01-01T00:00:00Z"
	}`, string(body))
}
