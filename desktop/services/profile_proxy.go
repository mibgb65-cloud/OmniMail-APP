package services

import (
	"context"

	"omnimail/internal/config"
	"omnimail/internal/sysproxy"
)

type ProxyStatusDTO struct {
	Mode                string `json:"mode"`
	Protocol            string `json:"protocol"`
	Address             string `json:"address"`
	DetectedSystemProxy string `json:"detectedSystemProxy"`
	SystemProxyEnabled  bool   `json:"systemProxyEnabled"`
}

func (s *ProfileService) GetProxyStatus() (ProxyStatusDTO, error) {
	settings, err := s.mgr.GetAppSettings()
	if err != nil {
		return ProxyStatusDTO{}, err
	}
	detected, enabled := sysproxy.InspectSystemProxy()
	return ProxyStatusDTO{settings.ProxyMode, settings.ProxyProtocol, settings.ProxyAddress, detected, enabled}, nil
}

func (s *ProfileService) TestProxyConnection(mode, protocol, address string) (sysproxy.ProxyTestResult, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return sysproxy.ProxyTestResult{}, err
	}
	p := config.AppSettingsPatch{ProxyMode: &mode, ProxyProtocol: &protocol, ProxyAddress: &address}
	settings, err := config.ResolveProxySettingsPatch(config.DefaultAppSettings(), p)
	if err != nil {
		return sysproxy.ProxyTestResult{}, err
	}
	ctx := sess.Ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return sysproxy.TestProxyConnectivity(ctx, sysproxy.ProxyPolicy{
		Mode: settings.ProxyMode, Protocol: settings.ProxyProtocol, Address: settings.ProxyAddress,
	}), nil
}
