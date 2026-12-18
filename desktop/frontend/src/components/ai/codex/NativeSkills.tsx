import { useEffect, useState } from "react";
import {
  ListCodexSkills,
  SetCodexSkillEnabled,
} from "../../../../bindings/omnimail/services/agentservice";
import { useApp } from "../../../state/AppContext";
import { useI18n } from "../../../i18n";
import type { AgentSkillMeta } from "../../../types/agent";
import { Button } from "../../ui/button";
import { Icon } from "../../common/Icon";
import { parseBackendError } from "../../../services/backendClient";
import "./native-skills.css";

export function NativeSkills({
  empty,
  filter,
  selectedSkillId,
  onSelect,
}: {
  empty: boolean;
  filter: string;
  selectedSkillId?: string;
  onSelect: (skill: AgentSkillMeta) => void;
}) {
  const { t } = useI18n();
  const { workspace } = useApp();
  const [managed, setManaged] = useState(false);
  const [list, setList] = useState<AgentSkillMeta[]>([]);
  const [revision, setRevision] = useState(0);
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    let current = true;
    void ListCodexSkills()
      .then((items) => {
        if (current) setList(items ?? []);
      })
      .catch((e) => {
        if (current) setError(parseBackendError(e).message);
      })
      .finally(() => {
        if (current) setLoading(false);
      });
    return () => {
      current = false;
    };
  }, [revision]);
  const toggle = async (item: AgentSkillMeta) => {
    if (saving) return;
    setSaving(true);
    setError("");
    try {
      await SetCodexSkillEnabled(item.id, !!item.disabled);
      setList((prev) =>
        prev.map((skill) =>
          skill.id === item.id ? { ...skill, disabled: !item.disabled } : skill,
        ),
      );
    } catch (e) {
      setError(parseBackendError(e).message);
    } finally {
      setSaving(false);
    }
  };
  const shown = list.filter(
    (item) =>
      (managed || !item.disabled) &&
      [item.slash, item.title, item.description].some((text) =>
        text.toLowerCase().includes(filter),
      ),
  );
  const shared = workspace.settings.agentCredentialMode !== "isolated";
  return (
    <>
      <div className="codex-skill-head">
        <strong>Codex</strong>
        {loading && <span role="status">{t("codexUi.processing")}</span>}
        <Button
          variant="ghost"
          size="sm"
          disabled={loading || saving}
          onClick={() => setManaged(!managed)}
        >
          {t(managed ? "mcp.doneBtn" : "codexUi.manageSkills")}
        </Button>
        <Button
          variant="iconCompact"
          aria-label={t("codexUi.refresh")}
          disabled={loading || saving}
          onClick={() => {
            setError("");
            setLoading(true);
            setRevision((v) => v + 1);
          }}
        >
          <Icon name="refresh" size={13} />
        </Button>
      </div>
      {managed && (
        <span className="codex-skill-note">
          {t(shared ? "codexUi.sharedSkillScope" : "codexUi.privateSkillScope")}
        </span>
      )}
      {error && (
        <span role="alert" className="codex-skill-note">
          {error}
        </span>
      )}
      {!error && !loading && !shown.length && (empty || managed) && (
        <span className="codex-skill-note">{t("codexUi.noSkill")}</span>
      )}
      {shown.map((item) =>
        managed ? (
          <div className="codex-skill-setting" key={item.id}>
            <span>{item.title}</span>
            <Button
              size="sm"
              variant="ghost"
              disabled={saving || item.id === selectedSkillId}
              aria-label={
                t(
                  item.disabled
                    ? "codexUi.enableSkill"
                    : "codexUi.disableSkill",
                ) +
                " " +
                item.title
              }
              onClick={() => void toggle(item)}
            >
              {t(
                item.disabled ? "codexUi.enableSkill" : "codexUi.disableSkill",
              )}
            </Button>
          </div>
        ) : (
          <Button
            variant="plain"
            key={item.id}
            className="agent-slash-item"
            aria-pressed={selectedSkillId === item.id}
            onClick={() => onSelect(item)}
          >
            <strong>{item.title}</strong>
            <span>{item.description}</span>
          </Button>
        ),
      )}
    </>
  );
}
