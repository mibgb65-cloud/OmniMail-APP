//go:build linux

package security

import (
	"context"
	"strings"

	"github.com/godbus/dbus/v5"
)

const (
	ssBusName       = "org.freedesktop.secrets"
	ssServicePath   = dbus.ObjectPath("/org/freedesktop/secrets")
	ssServiceIface  = "org.freedesktop.Secret.Service"
	ssCollectIface  = "org.freedesktop.Secret.Collection"
	ssItemIface     = "org.freedesktop.Secret.Item"
	ssSessionIface  = "org.freedesktop.Secret.Session"
	ssDefaultColObj = dbus.ObjectPath("/org/freedesktop/secrets/aliases/default")
)

type dbusSecretPayload struct {
	Session     dbus.ObjectPath
	Parameters  []byte
	Value       []byte
	ContentType string `dbus:"content_type"`
}

func dbusReadSecret(service, account string) (string, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), linuxSecretTimeout)
	defer cancel()

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return "", false
	}
	defer conn.Close()

	svcObj := conn.Object(ssBusName, ssServicePath)
	sessionPath, ok := openPlainSecretSession(ctx, svcObj)
	if !ok {
		return "", false
	}
	defer closeSecretSession(conn, sessionPath)

	attrs := map[string]string{
		"service":  service,
		"username": account,
	}
	var unlocked, locked []dbus.ObjectPath
	if err := svcObj.CallWithContext(ctx, ssServiceIface+".SearchItems", 0, attrs).Store(&unlocked, &locked); err != nil {
		return "", false
	}
	if len(unlocked) == 0 && len(locked) > 0 {
		var newlyUnlocked []dbus.ObjectPath
		var prompt dbus.ObjectPath
		if err := svcObj.CallWithContext(ctx, ssServiceIface+".Unlock", 0, locked[:1]).Store(&newlyUnlocked, &prompt); err == nil && prompt == "/" {
			unlocked = newlyUnlocked
		}
	}
	if len(unlocked) == 0 {
		return "", false
	}

	var sec dbusSecretPayload
	if err := conn.Object(ssBusName, unlocked[0]).CallWithContext(ctx, ssItemIface+".GetSecret", 0, sessionPath).Store(&sec); err != nil {
		return "", false
	}
	val := strings.TrimSpace(string(sec.Value))
	return val, val != ""
}

func dbusStoreSecret(service, account, hexSecret string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), linuxSecretTimeout)
	defer cancel()

	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return false
	}
	defer conn.Close()

	svcObj := conn.Object(ssBusName, ssServicePath)
	sessionPath, ok := openPlainSecretSession(ctx, svcObj)
	if !ok {
		return false
	}
	defer closeSecretSession(conn, sessionPath)

	var unlocked []dbus.ObjectPath
	var unlockPrompt dbus.ObjectPath
	_ = svcObj.CallWithContext(ctx, ssServiceIface+".Unlock", 0, []dbus.ObjectPath{ssDefaultColObj}).Store(&unlocked, &unlockPrompt)
	if unlockPrompt != "" && unlockPrompt != "/" {
		return false
	}

	props := map[string]dbus.Variant{
		ssItemIface + ".Label": dbus.MakeVariant("OmniMail Vault Master Key"),
		ssItemIface + ".Attributes": dbus.MakeVariant(map[string]string{
			"service":  service,
			"username": account,
		}),
	}
	secret := dbusSecretPayload{
		Session:     sessionPath,
		Parameters:  []byte{},
		Value:       []byte(hexSecret),
		ContentType: "text/plain; charset=utf8",
	}

	var itemPath, createPrompt dbus.ObjectPath
	err = conn.Object(ssBusName, ssDefaultColObj).
		CallWithContext(ctx, ssCollectIface+".CreateItem", 0, props, secret, true).
		Store(&itemPath, &createPrompt)
	if err != nil || itemPath == "/" || (createPrompt != "" && createPrompt != "/") {
		return false
	}
	return true
}

func openPlainSecretSession(ctx context.Context, svcObj dbus.BusObject) (dbus.ObjectPath, bool) {
	var out dbus.Variant
	var sessionPath dbus.ObjectPath
	if err := svcObj.CallWithContext(ctx, ssServiceIface+".OpenSession", 0, "plain", dbus.MakeVariant("")).Store(&out, &sessionPath); err != nil {
		return "", false
	}
	return sessionPath, sessionPath != "" && sessionPath != "/"
}

func closeSecretSession(conn *dbus.Conn, sessionPath dbus.ObjectPath) {
	if conn == nil || sessionPath == "" || sessionPath == "/" {
		return
	}
	_ = conn.Object(ssBusName, sessionPath).Call(ssSessionIface+".Close", 0).Err
}
