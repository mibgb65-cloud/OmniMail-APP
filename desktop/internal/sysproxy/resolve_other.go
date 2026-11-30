//go:build !windows

package sysproxy

func readSystemProxyConfig() (systemProxyConfig, bool) {
	return systemProxyConfig{}, false
}
