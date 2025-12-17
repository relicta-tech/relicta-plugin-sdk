package plugin

import (
	"os"

	goplugin "github.com/hashicorp/go-plugin"
)

const (
	// PluginName is the name used for the plugin map.
	PluginName = "relicta-plugin"

	// MagicCookieKey is the key for the plugin handshake.
	MagicCookieKey = "RELICTA_PLUGIN"

	// MagicCookieValue is the value for the plugin handshake.
	MagicCookieValue = "relicta-v1"
)

// Handshake is the handshake config for plugins.
var Handshake = goplugin.HandshakeConfig{
	ProtocolVersion:  ProtocolVersion,
	MagicCookieKey:   MagicCookieKey,
	MagicCookieValue: MagicCookieValue,
}

// PluginMap is the map of plugin implementations.
var PluginMap = map[string]goplugin.Plugin{
	PluginName: &GRPCPlugin{},
}

// Serve starts the plugin server with the given plugin implementation.
// This should be called from the plugin's main function:
//
//	func main() {
//	    plugin.Serve(&MyPlugin{})
//	}
func Serve(impl Plugin) {
	goplugin.Serve(&goplugin.ServeConfig{
		HandshakeConfig: Handshake,
		Plugins: map[string]goplugin.Plugin{
			PluginName: &GRPCPlugin{Impl: impl},
		},
		GRPCServer: goplugin.DefaultGRPCServer,
	})
}

// ServeTest starts the plugin server in test mode.
// This returns a reattach config for the test harness.
func ServeTest(impl Plugin) (*goplugin.ReattachConfig, func()) {
	reattach := make(chan *goplugin.ReattachConfig, 1)
	closeCh := make(chan struct{})

	go func() {
		goplugin.Serve(&goplugin.ServeConfig{
			HandshakeConfig: Handshake,
			Plugins: map[string]goplugin.Plugin{
				PluginName: &GRPCPlugin{Impl: impl},
			},
			GRPCServer: goplugin.DefaultGRPCServer,
			Test: &goplugin.ServeTestConfig{
				ReattachConfigCh: reattach,
				CloseCh:          closeCh,
			},
		})
	}()

	return <-reattach, func() { close(closeCh) }
}

// IsPlugin returns true if the current process is running as a plugin.
func IsPlugin() bool {
	return os.Getenv(MagicCookieKey) == MagicCookieValue
}
