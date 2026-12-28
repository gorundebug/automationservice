package config

import (
	"encoding/json"
	"testing"

	runtimecfg "github.com/gorundebug/servicelib/runtime/config"
	"github.com/stretchr/testify/require"
)

func TestFrozenConfigurationPreservesArbitraryProperties(t *testing.T) {
	var original Config
	require.NoError(t, runtimecfg.DecodeConfigurationOverlays(&original, []byte("RootKey: root\nservices:\n  automationService:\n    ServiceKey: service\nstreams:\n  localSchedule:\n    StreamKey: stream\n")))
	snapshot, err := json.Marshal(&original)
	require.NoError(t, err)
	var document map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(snapshot, &document))
	require.Contains(t, document, "services")
	require.NotContains(t, document, "Services")
	var services map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(document["services"], &services))
	require.Contains(t, services, "automationService")
	var frozen Config
	require.NoError(t, json.Unmarshal(snapshot, &frozen))
	for _, check := range []struct {
		properties    runtimecfg.Properties
		key, expected string
	}{
		{frozen.Properties(), "RootKey", "root"},
		{frozen.Services.AutomationService.Properties(), "ServiceKey", "service"},
		{frozen.Streams.LocalSchedule.Properties(), "StreamKey", "stream"},
	} {
		value, found, err := check.properties.String(check.key)
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, check.expected, value)
	}
}
