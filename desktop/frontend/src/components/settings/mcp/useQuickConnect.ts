import { useState } from "react";
import { useI18n, type TranslationKey } from "../../../i18n";
import { useApp } from "../../../state/AppContext";
import { mcpApi, parseBackendError } from "../../../services/backendClient";
import { isWailsDesktop } from "../../../state/storageHelpers";
import type {
  McpCreateKeyInput,
  McpCreateKeyResult,
  McpScope,
} from "../../../types/mcp";
import { isEligibleMcpAccount } from "./McpKeyAccountFields";
import {
  importPlugin,
  type PluginTarget,
  type ImportedPlugin,
} from "./PluginResult";
import { usePermissionCatalog } from "./catalog/PermissionCatalog";
import { catalogFor, groupTools } from "./catalog/permissions";
import { updateScope, workspaceScopes } from "./mcpPermissions";

const defaultScopes: McpScope[] = [
  "read_meta",
  "read_folders",
  "read_body",
  "read_attachments",
  "write_draft",
  "read_calendar",
  "ui_control",
];

export function useQuickConnect() {
  const { t } = useI18n();
  const { workspace, mcpStore } = useApp();
  const { status } = mcpStore;
  const [target, setTarget] = useState<PluginTarget>("codex");
  const catalog = usePermissionCatalog();
  const groups = groupTools(catalogFor(catalog, "mcp"));
  const [ids, setIds] = useState<string[]>([]);
  const [allAccounts, setAllAccounts] = useState(false);
  const [scopes, setScopes] = useState<McpScope[]>(defaultScopes);
  const [allowOtp, setAllowOtp] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [pending, setPending] = useState<McpCreateKeyResult>();
  const [result, setResult] = useState<ImportedPlugin>();
  const accounts = workspace.accounts.filter(isEligibleMcpAccount);
  const clients = [
    ["codex", "Codex"],
    ["claude_code", "Claude Code"],
    ["generic", t("codexUi.generic")],
  ] as const;
  const validIds = new Set(accounts.map((account) => account.id));
  const selected = ids.filter((id) => validIds.has(id));
  const allowed = groups.filter(
    ({ tools }) => allAccounts || tools.some((tool) => !tool.allAccounts),
  );
  const active = scopes.filter((scope) =>
    allowed.some((group) => group.scope === scope),
  );
  const title = clients.find(([id]) => id === target)![1];
  const unavailable =
    status.profileLocked || (status.enabled && !status.running);
  const input: McpCreateKeyInput = {
    name: title,
    preset: target,
    transport: "mcp",
    allowedAccountIds: allAccounts ? [] : selected,
    allAccounts,
    scopes: active,
    sendPolicy: active.includes("send_mail") ? "approval" : "disabled",
    hourlySendLimit: 10,
    allowOtpPlaintext: active.includes("read_body") && allowOtp,
  };
  const missing: TranslationKey | null = !accounts.length
    ? "mcp.accountPickerEmpty"
    : !allAccounts && !selected.length
      ? "codexUi.manualHint"
      : !allAccounts && selected.length > 256
        ? "access.accountLimit"
        : !catalog.length
          ? "access.unavailable"
          : !active.length
            ? "mcp.keyPermissionRequired"
            : null;
  const install = async () => {
    if (missing || busy || unavailable) return;
    setError("");
    setBusy(true);
    try {
      if (!isWailsDesktop()) {
        setError(t("codexUi.demo"));
        return;
      }
      if (!status.enabled) {
        const enabled = await mcpStore.updateServerConfig(true, status.port);
        if (!enabled.ok) {
          setError(enabled.error.message);
          return;
        }
      }
      const key = pending ?? (await mcpApi.createClientKey(input));
      setPending(key);
      const connected = await importPlugin(key, target);
      setResult(connected);
      setPending(undefined);
    } catch (err) {
      setError(parseBackendError(err).message);
    } finally {
      setBusy(false);
      void mcpStore.refreshAll();
    }
  };
  const reset = () => {
    setError("");
    setPending(undefined);
    setResult(undefined);
    setIds([]);
    setAllAccounts(false);
    setScopes(defaultScopes);
    setAllowOtp(false);
  };
  const locked = busy || !!pending;
  const action =
    target === "codex"
      ? t("codexUi.codexInstall")
      : target === "claude_code"
        ? t("codexUi.claudeInstall")
        : t("codexUi.setup");

  return {
    target,
    setTarget,
    input,
    groups,
    missing,
    setIds,
    setAllowOtp,
    onAll(value: boolean) {
      setAllAccounts(value);
      if (!value)
        setScopes((prev) =>
          prev.filter((scope) => !workspaceScopes.includes(scope)),
        );
    },
    onScope(scope: McpScope, checked: boolean) {
      setScopes((prev) => updateScope(prev, scope, checked));
      if (!checked && scope === "read_body") setAllowOtp(false);
    },
    restoreDefaults() {
      setScopes(defaultScopes);
      setAllowOtp(false);
    },
    busy,
    error,
    setError,
    pending,
    result,
    accounts,
    clients,
    selected,
    unavailable,
    install,
    reset,
    locked,
    action,
  };
}
