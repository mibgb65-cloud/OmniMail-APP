export type JmapAuthMode = "token" | "basic";

export interface JmapConnection {
  authMode: JmapAuthMode;
  sessionUrl: string;
  username: string;
  certFingerprint?: string;
}

export function validJmapEndpoint(raw: string): boolean {
  const value = raw.trim();
  if (!value) return true;
  if (
    value.length > 4096 ||
    !/^https?:\/\//i.test(value) ||
    value.includes("#")
  )
    return false;
  try {
    const url = new URL(value);
    return (
      Boolean(url.hostname) &&
      !url.username &&
      !url.password &&
      (url.protocol === "https:" ||
        ["localhost", "127.0.0.1", "[::1]"].includes(url.hostname))
    );
  } catch {
    return false;
  }
}

export function validJmapCredential(
  config: JmapConnection,
  secret: string,
  optional = false,
): boolean {
  if (
    !validJmapEndpoint(config.sessionUrl) ||
    config.username.length > 512 ||
    (config.authMode === "basic" && config.username.includes(":"))
  )
    return false;
  const fingerprint = config.certFingerprint?.trim().replace(/:/g, "");
  if (
    fingerprint &&
    (!config.sessionUrl.trim().startsWith("https://") ||
      !/^[0-9a-f]{64}$/i.test(fingerprint))
  )
    return false;
  const value = config.authMode === "token" ? secret.trim() : secret;
  return (
    (optional || value.length > 0) &&
    value.length <= 4096 &&
    (config.authMode !== "token" || !/\s/.test(value))
  );
}
